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
	"time"

	"github.com/olekukonko/tablewriter"
	"tradestation-go"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var today bool

// trxCmd represents the trx command
var trxCmd = &cobra.Command{
	Use:   "trx",
	Short: "Download transactions from tradestation",
	Run: func(cmd *cobra.Command, args []string) {
		api := tradestation.New()
		accounts, err := api.GetAccounts()
		if err != nil {
			log.Error().Err(err).Msg("Error getting accounts")
		}

		for _, account := range accounts {
			if account.Alias != "" {
				fmt.Printf("# Orders for account %s (%s)\n", account.Alias, account.AccountID)
			} else {
				fmt.Printf("# Orders for account %s (%s)\n", account.AccountID, account.AccountType)
			}

			// Get account orders
			var orders []*tradestation.Order
			if today {
				orders, err = account.GetOrders()
				fmt.Println("showing todays transactions")
			} else {
				orders, err = account.GetHistoricalOrders(time.Now().AddDate(0, 0, -30))
			}
			if err != nil {
				log.Error().Err(err).Str("AccountID", account.AccountID).Msg("error getting orders for account")
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"Closed Date", "Type", "Ticker", "Status", "Order ID", "Filled Price", "Exec Qty", "Req Qty", "Commission"})
			table.SetBorder(false) // Set Border to false

			for _, o := range orders {
				row := []string{o.ClosedDateTime.Format("2006-01-02 15:04:05 EST"), o.Legs[0].BuyOrSell, o.Legs[0].Symbol, o.StatusDescription, o.OrderID, fmt.Sprintf("$%.2f", o.FilledPrice), fmt.Sprintf("%d", o.Legs[0].ExecQuantity), fmt.Sprintf("%d", o.Legs[0].QuantityOrdered), fmt.Sprintf("%.2f", o.CommissionFee)}
				table.Append(row)
			}

			table.Render()
			fmt.Printf("\n")
		}
	},
}

func init() {
	rootCmd.AddCommand(trxCmd)
	trxCmd.Flags().BoolVar(&today, "today", false, "load todays orders")
}
