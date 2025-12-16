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

// quoteCmd represents the quote command
var quoteCmd = &cobra.Command{
	Use:   "quote <ticker> ...",
	Short: "Get current ticker quotes",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		api := tradestation.New()
		quotes, err := api.GetQuotes(args)
		if err != nil {
			log.Error().Err(err).Msg("fetching quotes failed")
			return
		}

		if len(quotes) < 1 {
			return
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Ticker", "Bid/Ask", "VWAP", "PctChange", "Open", "High", "Low", "Close", "Volume"})
		table.SetBorder(false) // Set Border to false

		for _, q := range quotes {
			row := []string{q.Symbol, fmt.Sprintf("%.2f/%.2f (%.2f)", q.Bid, q.Ask, q.Ask-q.Bid), fmt.Sprintf("%.2f", q.VWAP), fmt.Sprintf("%.2f%%", q.NetChangePct), fmt.Sprintf("$%.2f", q.Open), fmt.Sprintf("$%.2f", q.High), fmt.Sprintf("$%.2f", q.Low), fmt.Sprintf("$%.2f", q.Close), fmt.Sprintf("%d", q.Volume)}
			if q.NetChangePct < 0 {
				table.Rich(row, []tablewriter.Colors{{tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}, {tablewriter.Normal, tablewriter.FgRedColor}})
			} else {
				table.Rich(row, []tablewriter.Colors{{tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}, {tablewriter.Normal, tablewriter.FgGreenColor}})
			}
		}

		table.Render()
		fmt.Printf("\nAs of: %s\n", quotes[0].TradeTime.String())
	},
}

func init() {
	rootCmd.AddCommand(quoteCmd)
}
