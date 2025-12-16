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

package cmd

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"tradestation-go"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

// balanceCmd represents the balance command
var balanceCmd = &cobra.Command{
	Use:   "balance",
	Short: "Get current ticker balances",
	Run: func(cmd *cobra.Command, args []string) {
		api := tradestation.New()

		accounts, err := api.GetAccounts()
		if err != nil {
			log.Error().Err(err).Msg("Error getting accounts")
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Account ID", "Account Type", "Cash Balance", "Buying Power"})
		table.SetBorder(false) // Set Border to false

		for _, account := range accounts {
			// Get account balances
			balance, err := account.GetBalances()
			if err != nil {
				log.Error().Err(err).Str("AccountID", account.AccountID).Msg("error getting orders for account")
				continue
			}

			row := []string{account.AccountID, account.AccountType, fmt.Sprintf("%.2f", balance.CashBalance), fmt.Sprintf("%.2f", balance.BuyingPower)}
			table.Append(row)
		}

		table.Render()
		fmt.Printf("\n")
	},
}

func init() {
	rootCmd.AddCommand(balanceCmd)
}
