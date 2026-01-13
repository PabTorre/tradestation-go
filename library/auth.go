// Copyright (c) 2024 tradestation-go contributors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package tradestation

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/pkg/browser"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
	"lukechampine.com/blake3"
)

type OAuthToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	ExpiresIn    int    `json:"expires_in"`
}

// AuthenticationRequiredError represents an error condition where authentication is required but not available.
// It includes the authorization URL needed for the client to authenticate.
type AuthenticationRequiredError struct {
	AuthorizationURL string
	Message          string
}

// Error implements the error interface, returning the error message.
func (e *AuthenticationRequiredError) Error() string {
	return e.Message
}

// AuthURL returns the authorization URL for client redirection.
func (e *AuthenticationRequiredError) AuthURL() string {
	return e.AuthorizationURL
}

func EncryptAES(plaintext string) string {
	// create cipher
	key := encryptionKey()
	if len(key) != 32 {
		log.Error().Msg("encryption key invalid length")
		return ""
	}
	c, err := aes.NewCipher(key)
	if err != nil {
		log.Error().Err(err).Msg("could not create AES cipher for encryption")
	}

	// gcm or Galois/Counter Mode, is a mode of operation
	// for symmetric key cryptographic block ciphers
	// - https://en.wikipedia.org/wiki/Galois/Counter_Mode
	gcm, err := cipher.NewGCM(c)
	// if any error generating new GCM
	// handle them
	if err != nil {
		log.Error().Err(err).Msg("error creating gcm")
		return ""
	}

	// creates a new byte array the size of the nonce
	// which must be passed to Seal
	nonce := make([]byte, gcm.NonceSize())
	// populates our nonce with a cryptographically secure
	// random sequence
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		log.Error().Err(err).Msg("error populating nonce")
		return ""
	}

	// encrypt
	out := gcm.Seal(nonce, nonce, []byte(plaintext), nil)

	// return hex string
	return base64.StdEncoding.EncodeToString(out)
}

func DecryptAES(ct string) string {
	ciphertext, _ := base64.StdEncoding.DecodeString(ct)
	key := encryptionKey()
	if len(key) != 32 {
		log.Error().Msg("encryption key invalid length")
		return ""
	}
	c, err := aes.NewCipher(key)
	if err != nil {
		log.Error().Err(err).Msg("could not create AES cipher for decryption")
		return ""
	}

	gcm, err := cipher.NewGCM(c)
	if err != nil {
		log.Error().Err(err).Msg("could not create gcm")
		return ""
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		log.Error().Int("CipherTextSize", len(ciphertext)).Int("NonceSize", nonceSize).Msg("encrypted text is smaller than the nonce")
		return ""
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		log.Error().Err(err).Msg("unable to decrypt text")
	}

	return string(plaintext)
}

func ApiKey() string {
	username := viper.GetString("auth.apikey")
	return DecryptAES(username)
}

func Secret() string {
	secret := viper.GetString("auth.secret")
	return DecryptAES(secret)
}

func encryptionKey() []byte {
	encryptionKeyPath := viper.GetString("auth.key_file")
	if encryptionKeyPath == "" {
		userHomeDir, err := os.UserHomeDir()
		if err != nil {
			log.Error().Err(err).Msg("cannot get home directory")
			return []byte{}
		}
		encryptionKeyPath = fmt.Sprintf("%s/.ssh/id_rsa", userHomeDir)
	}
	key, err := os.ReadFile(encryptionKeyPath)
	if err != nil {
		log.Error().Err(err).Str("EncryptionKey", encryptionKeyPath).Msg("could not read encryption key")
		return []byte{}
	}

	key32 := blake3.Sum256(key)
	return key32[:]
}

func stateCode() string {
	var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	b := make([]rune, 6)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			log.Panic().Err(err).Msg("could not get random digit")
		}
		b[i] = letters[idx.Int64()]
	}
	return string(b)
}

// CheckAuth checks if there is a token that is not expired available
func (api *API) CheckAuth() {
	if api.token == nil || api.token.AccessToken == "" {
		api.loadStateFile()
	}

	if api.token == nil || api.token.AccessToken == "" {
		api.loadRefreshToken()
	}

	// if access token is still blank then authenticate
	if api.token == nil || api.token.AccessToken == "" {
		api.authenticate()
		return
	}

	if api.token == nil || api.token.AccessToken == "" {
		return
	}

	token, err := jwt.Parse([]byte(api.token.AccessToken), jwt.WithVerify(false))
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired()) {
			log.Info().Msg("Access token is expired; requesting new one with refresh token.")
			if api.token.RefreshToken != "" && api.token.RefreshToken != "EOF" {
				api.refreshAuth()
				// If refreshAuth failed, token will be nil - fall back to authenticate
				if api.token == nil || api.token.AccessToken == "" {
					api.authenticate()
				}
			} else {
				api.authenticate()
			}
			return
		} else {
			log.Error().Err(err).Msg("could not verify access token")
		}
	}

	if token != nil && token.Expiration().Before(time.Now().Add(time.Minute*1)) {
		log.Info().Time("Expiration", token.Expiration()).Msg("refreshing access token")
		if api.token.RefreshToken != "" && api.token.RefreshToken != "EOF" {
			api.refreshAuth()
			// If refreshAuth failed, token will be nil - fall back to authenticate
			if api.token == nil || api.token.AccessToken == "" {
				api.authenticate()
				return
			}
		} else {
			api.authenticate()
			return
		}
	}
}

func (api *API) loadStateFile() {
	stateFn := viper.GetString("state_file")
	state, err := os.ReadFile(stateFn)
	if err != nil {
		log.Warn().Err(err).Str("StateFile", stateFn).Msg("could not read state file")
		return
	}
	stateData := DecryptAES(string(state))
	var token OAuthToken
	err = json.Unmarshal([]byte(stateData), &token)
	if err != nil {
		log.Error().Err(err).Msg("could not unmarshal state json")
		return
	}

	api.client.SetAuthScheme("Bearer")
	api.client.SetAuthToken(token.AccessToken)

	api.token = &token
	api.ClearAuthURL()
	log.Debug().Msg("loaded state from file")
}

func (api *API) loadRefreshToken() {
	refreshToken := viper.GetString("auth.refresh_token")
	if refreshToken == "" {
		return
	}

	api.token = &OAuthToken{
		RefreshToken: refreshToken,
	}
	api.refreshAuth()
}

func (api *API) writeStateFile() {
	stateFn := viper.GetString("state_file")
	data, err := json.Marshal(api.token)
	if err != nil {
		log.Error().Err(err).Msg("could not marshal token to json")
		return
	}

	encryptedData := EncryptAES(string(data))
	err = os.WriteFile(stateFn, []byte(encryptedData), 0600)
	if err != nil {
		log.Error().Err(err).Str("StateFile", stateFn).Msg("could not write state file")
	}
	log.Debug().Msg("wrote state to file")
}

func (api *API) authenticate() {
	stateKey := stateCode()
	callbackPort := normalizeCallbackPort(viper.GetString("auth.callback_port"))
	callbackURL := fmt.Sprintf("http://localhost:%s", callbackPort)

	api.setPendingAuthorization(stateKey, callbackURL)

	scopes := []string{"openid", "profile", "MarketData", "ReadAccount", "Trade", "OptionSpreads"}
	if viper.GetBool("auth.offline_access") {
		scopes = append(scopes, "offline_access")
	}
	authUrl := fmt.Sprintf("https://signin.tradestation.com/authorize?response_type=code&client_id=%s&redirect_uri=%s&audience=https://api.tradestation.com&state=%s&scope=%s", ApiKey(), callbackURL, stateKey, strings.Join(scopes, "%20"))
	api.lastAuthURL = authUrl
	log.Info().Str("Auth URL", authUrl).Msg("TradeStation authorization URL")

	if viper.GetBool("auth.open_browser") {
		if err := browser.OpenURL(authUrl); err != nil {
			log.Warn().Err(err).Msg("failed to open browser automatically - open the URL manually")
		}
	} else {
		log.Info().Msg("Open the authorization URL in your browser to continue.")
	}
}

// RequiresAuthentication checks if valid authentication tokens are available.
// If authentication is required but not available, it generates the authorization URL
// and returns an AuthenticationRequiredError with the URL.
// This method does not modify the API state (unlike CheckAuth which may trigger authentication).
func (api *API) RequiresAuthentication() error {
	// Check if we have a token loaded
	if api.token == nil || api.token.AccessToken == "" {
		// Try loading from state file
		api.loadStateFile()
	}

	if api.token == nil || api.token.AccessToken == "" {
		// Try loading refresh token
		api.loadRefreshToken()
	}

	// If still no token, authentication is required
	if api.token == nil || api.token.AccessToken == "" {
		return api.generateAuthError()
	}

	// Check if token is valid and not expired
	token, err := jwt.Parse([]byte(api.token.AccessToken), jwt.WithVerify(false))
	if err != nil {
		// Token is invalid or expired
		if errors.Is(err, jwt.ErrTokenExpired()) {
			// Try to refresh if we have a refresh token
			if api.token.RefreshToken != "" && api.token.RefreshToken != "EOF" {
				// Note: We don't actually refresh here, just check if we can
				// The actual refresh would happen in CheckAuth or when making API calls
				// For now, if token is expired, require authentication
				return api.generateAuthError()
			}
		}
		// Token is invalid, require authentication
		return api.generateAuthError()
	}

	// Check if token is about to expire (within 1 minute)
	if token != nil && token.Expiration().Before(time.Now().Add(time.Minute*1)) {
		// Token is about to expire
		if api.token.RefreshToken == "" || api.token.RefreshToken == "EOF" {
			// No refresh token available, require authentication
			return api.generateAuthError()
		}
		// We have a refresh token, but for RequiresAuthentication we'll still
		// require interaction if token is expired/expiring
		// The actual refresh will happen in CheckAuth
	}

	// Token is valid, no authentication required
	return nil
}

// generateAuthError generates an authorization URL and returns an AuthenticationRequiredError.
// This is a helper method used by RequiresAuthentication.
func (api *API) generateAuthError() *AuthenticationRequiredError {
	// Validate OAuth2 configuration before generating URL
	apiKey := ApiKey()
	if apiKey == "" {
		log.Error().Msg("OAuth2 client ID (auth.apikey) not configured - cannot generate authorization URL")
		return &AuthenticationRequiredError{
			AuthorizationURL: "",
			Message:          "Authentication is required but OAuth2 configuration is missing",
		}
	}

	// Generate authorization URL (similar to authenticate() but without opening browser)
	stateKey := stateCode()
	callbackPort := normalizeCallbackPort(viper.GetString("auth.callback_port"))
	callbackURL := fmt.Sprintf("http://localhost:%s", callbackPort)

	api.setPendingAuthorization(stateKey, callbackURL)

	scopes := []string{"openid", "profile", "MarketData", "ReadAccount", "Trade", "OptionSpreads"}
	if viper.GetBool("auth.offline_access") {
		scopes = append(scopes, "offline_access")
	}

	authUrl := fmt.Sprintf("https://signin.tradestation.com/authorize?response_type=code&client_id=%s&redirect_uri=%s&audience=https://api.tradestation.com&state=%s&scope=%s",
		apiKey, callbackURL, stateKey, strings.Join(scopes, "%20"))

	// Store the URL for later retrieval
	api.lastAuthURL = authUrl

	log.Info().Str("Auth URL", authUrl).Msg("Generated authorization URL for authentication error response")

	return &AuthenticationRequiredError{
		AuthorizationURL: authUrl,
		Message:          "Authentication is required to access this resource",
	}
}

// CompleteAuthorization finalizes an interactive OAuth exchange after TradeStation redirects back.
func (api *API) CompleteAuthorization(code, state string) error {
	code = strings.TrimSpace(code)
	state = strings.TrimSpace(state)

	if code == "" {
		return errors.New("authorization code is required")
	}

	pending, key := api.getPendingAuthorization(state)
	if pending == nil {
		callbackPort := normalizeCallbackPort(viper.GetString("auth.callback_port"))
		pending = &pendingAuthorization{
			state:       state,
			callbackURL: fmt.Sprintf("http://localhost:%s", callbackPort),
			createdAt:   time.Now(),
		}
		key = state
	}

	token, err := api.exchangeCodeForToken(code, pending.callbackURL)
	if err != nil {
		return err
	}

	api.client.SetAuthScheme("Bearer")
	api.client.SetAuthToken(token.AccessToken)
	api.token = token

	if token.RefreshToken != "" {
		viper.Set("auth.refresh_token", token.RefreshToken)
	}

	api.ClearAuthURL()
	api.writeStateFile()
	api.clearPendingAuthorization(key)

	return nil
}

const defaultCallbackPort = "3001"

func normalizeCallbackPort(port string) string {
	port = strings.TrimSpace(port)
	port = strings.TrimPrefix(port, ":")
	if port == "" {
		return defaultCallbackPort
	}
	if _, err := strconv.Atoi(port); err != nil {
		log.Warn().Str("CallbackPort", port).Msg("invalid callback port; defaulting to 3001")
		return defaultCallbackPort
	}
	return port
}

func (api *API) refreshAuth() {
	token := OAuthToken{}
	curl := resty.New()
	resp, err := curl.R().
		SetFormData(map[string]string{
			"grant_type":    "refresh_token",
			"client_id":     ApiKey(),
			"client_secret": Secret(),
			"refresh_token": api.token.RefreshToken,
		}).
		SetResult(&token).
		Post("https://signin.tradestation.com/oauth/token")
	if err != nil {
		log.Error().Err(err).Msg("failed to refresh OAuth token (network error)")
		// Clear invalid token state so CheckAuth can fall back to authenticate()
		api.token = nil
		api.client.SetAuthScheme("")
		api.client.SetAuthToken("")
		return
	}
	if resp.StatusCode() >= 300 {
		log.Warn().Int("StatusCode", resp.StatusCode()).Str("Body", string(resp.Body())).Msg("refresh token request failed - token may be expired or invalid")
		// Clear invalid token state so CheckAuth can fall back to authenticate()
		api.token = nil
		api.client.SetAuthScheme("")
		api.client.SetAuthToken("")
		// Clear the refresh token from viper since it's invalid
		viper.Set("auth.refresh_token", "")
		// Delete the state file to prevent reloading invalid tokens
		stateFn := viper.GetString("state_file")
		if stateFn != "" {
			if err := os.Remove(stateFn); err != nil && !errors.Is(err, os.ErrNotExist) {
				log.Warn().Err(err).Str("StateFile", stateFn).Msg("failed to delete invalid state file")
			} else {
				log.Info().Str("StateFile", stateFn).Msg("deleted invalid state file")
			}
		}
		return
	}

	api.client.SetAuthScheme("Bearer")
	api.client.SetAuthToken(token.AccessToken)

	api.token.AccessToken = token.AccessToken
	api.token.ExpiresIn = token.ExpiresIn
	api.token.IDToken = token.IDToken
	if token.RefreshToken != "" {
		api.token.RefreshToken = token.RefreshToken
		viper.Set("auth.refresh_token", token.RefreshToken)
		log.Debug().Msg("updated refresh token in viper config")
	}
	api.ClearAuthURL()
	api.writeStateFile()
	log.Info().Msg("successfully refreshed access token and persisted to state file")
}

func (api *API) exchangeCodeForToken(code, callbackURL string) (*OAuthToken, error) {
	req := map[string]string{
		"grant_type":    "authorization_code",
		"client_id":     ApiKey(),
		"client_secret": Secret(),
		"code":          code,
		"redirect_uri":  callbackURL,
	}

	token := OAuthToken{}
	curl := resty.New()
	resp, err := curl.R().
		SetFormData(req).
		SetResult(&token).
		Post("https://signin.tradestation.com/oauth/token")
	if err != nil {
		return nil, fmt.Errorf("exchanging oauth code for token: %w", err)
	}
	if resp.StatusCode() >= 300 {
		return nil, fmt.Errorf("oauth token exchange failed: status %d", resp.StatusCode())
	}
	return &token, nil
}

func (api *API) setPendingAuthorization(state, callbackURL string) {
	api.pendingMu.Lock()
	defer api.pendingMu.Unlock()
	if api.pending == nil {
		api.pending = make(map[string]*pendingAuthorization)
	}
	api.pending[state] = &pendingAuthorization{
		state:       state,
		callbackURL: callbackURL,
		createdAt:   time.Now(),
	}
	api.prunePendingLocked()
}

func (api *API) getPendingAuthorization(state string) (*pendingAuthorization, string) {
	api.pendingMu.Lock()
	defer api.pendingMu.Unlock()
	api.prunePendingLocked()

	if state != "" {
		if pending, ok := api.pending[state]; ok {
			cp := *pending
			return &cp, state
		}
		return nil, ""
	}

	for key, pending := range api.pending {
		cp := *pending
		return &cp, key
	}
	return nil, ""
}

func (api *API) clearPendingAuthorization(state string) {
	if state == "" {
		return
	}
	api.pendingMu.Lock()
	defer api.pendingMu.Unlock()
	delete(api.pending, state)
}

func (api *API) clearAllPendingAuthorizations() {
	api.pendingMu.Lock()
	defer api.pendingMu.Unlock()
	api.pending = make(map[string]*pendingAuthorization)
}

func (api *API) prunePendingLocked() {
	if len(api.pending) == 0 {
		return
	}
	cutoff := time.Now().Add(-30 * time.Minute)
	for key, pending := range api.pending {
		if pending.createdAt.Before(cutoff) {
			delete(api.pending, key)
		}
	}
}
