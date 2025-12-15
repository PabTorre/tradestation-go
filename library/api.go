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
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/spf13/viper"
)

type API struct {
	token       *OAuthToken
	baseUrl     string
	client      *resty.Client
	lastAuthURL string
	pending     map[string]*pendingAuthorization
	pendingMu   sync.Mutex
}

func New() *API {
	api := &API{
		token:       nil,
		baseUrl:     viper.GetString("sim"),
		client:      resty.New(),
		lastAuthURL: "",
		pending:     make(map[string]*pendingAuthorization),
	}
	if viper.GetString("mode") == "live" {
		api.baseUrl = viper.GetString("live")
	}
	api.client = api.client.SetBaseURL(api.baseUrl)
	api.client.SetDebug(viper.GetBool("debug"))
	return api
}

type pendingAuthorization struct {
	state       string
	callbackURL string
	createdAt   time.Time
}

func (api *API) LastAuthURL() string {
	return api.lastAuthURL
}

func (api *API) ClearAuthURL() {
	api.lastAuthURL = ""
}

func (api *API) Token() *OAuthToken {
	if api.token == nil {
		return nil
	}
	cp := *api.token
	return &cp
}

func (api *API) ResetAuthState() {
	api.token = nil
	api.ClearAuthURL()
	api.client.SetAuthToken("")
	api.clearAllPendingAuthorizations()
}
