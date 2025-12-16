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

// posCmd represents the pos command
var posCmd = &cobra.Command{
	Use:   "pos",
	Short: "Download positions from tradestation",
	Run: func(cmd *cobra.Command, args []string) {
		api := tradestation.New()
		accounts, err := api.GetAccounts()
		if err != nil {
			log.Error().Err(err).Msg("Error getting accounts")
		}

		for _, account := range accounts {
			if account.Alias != "" {
				fmt.Printf("# Positions for account %s (%s)\n\n", account.Alias, account.AccountID)
			} else {
				fmt.Printf("# Positions for account %s (%s)\n\n", account.AccountID, account.AccountType)
			}

			// Get account positions
			positions, err := account.GetPositions()
			if err != nil {
				log.Error().Err(err).Str("AccountID", account.AccountID).Msg("error getting orders for account")
				continue
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.SetHeader([]string{"Ticker", "Pos ID", "Acquired On", "Qty", "Mkt Val", "Total Cost", "P&L", "Today's P&L"})
			table.SetBorder(false) // Set Border to false

			for _, p := range positions {
				row := []string{p.Symbol, p.PositionID, p.Timestamp.Format("2006-01-02 15:04:05 EST"), fmt.Sprintf("%d", p.Quantity), fmt.Sprintf("$%.2f", p.MarketValue), fmt.Sprintf("$%.2f", p.TotalCost), fmt.Sprintf("%.2f (%.2f%%)", p.UnrealizedProfitLoss, p.UnrealizedProfitLossPercent), fmt.Sprintf("%.2f", p.TodaysProfitLoss)}
				rowColor := tablewriter.FgGreenColor
				todaysColor := tablewriter.FgGreenColor
				if p.UnrealizedProfitLossPercent < 0 {
					rowColor = tablewriter.FgRedColor
				}
				if p.TodaysProfitLoss < 0 {
					todaysColor = tablewriter.FgRedColor
				}

				table.Rich(row, []tablewriter.Colors{{tablewriter.Normal, rowColor}, {tablewriter.Normal, rowColor}, {tablewriter.Normal, rowColor}, {tablewriter.Normal, rowColor}, {tablewriter.Normal, rowColor}, {tablewriter.Normal, rowColor}, {tablewriter.Normal, rowColor}, {tablewriter.Normal, rowColor}, {tablewriter.Normal, todaysColor}})
			}

			table.Render()
			fmt.Printf("\n")
		}
	},
}

func init() {
	rootCmd.AddCommand(posCmd)
}
