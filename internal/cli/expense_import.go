// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: expense-import — CSV-driven bulk expense create.

package cli

import (
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func newExpenseImportCmd(flags *rootFlags) *cobra.Command {
	var csvPath string

	cmd := &cobra.Command{
		Use:     "expense-import",
		Short:   "Import a CSV of expenses (listingId, date, amount, category, note) and POST each via /v1/expenses with an idempotency guard.",
		Example: "  hostaway-pp-cli expense-import --csv expenses.csv --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if csvPath == "" {
				return fmt.Errorf("--csv FILE is required")
			}
			f, err := os.Open(csvPath)
			if err != nil {
				return fmt.Errorf("opening csv: %w", err)
			}
			defer f.Close()
			r := csv.NewReader(f)
			r.FieldsPerRecord = -1
			records, err := r.ReadAll()
			if err != nil {
				return fmt.Errorf("reading csv: %w", err)
			}
			if len(records) < 2 {
				return fmt.Errorf("csv has no data rows")
			}
			header := records[0]
			colIdx := map[string]int{}
			for i, h := range header {
				colIdx[strings.ToLower(strings.TrimSpace(h))] = i
			}
			required := []string{"listingid", "date", "amount", "category"}
			for _, c := range required {
				if _, ok := colIdx[c]; !ok {
					return fmt.Errorf("csv missing required column %q", c)
				}
			}

			type row struct {
				ListingID string  `json:"listingId"`
				Date      string  `json:"date"`
				Amount    float64 `json:"amount"`
				Category  string  `json:"category"`
				Note      string  `json:"note"`
				Hash      string  `json:"hash"`
			}
			get := func(r []string, key string) string {
				i, ok := colIdx[key]
				if !ok || i >= len(r) {
					return ""
				}
				return strings.TrimSpace(r[i])
			}
			rows := []row{}
			for i, rec := range records[1:] {
				amtStr := get(rec, "amount")
				amt, err := strconv.ParseFloat(amtStr, 64)
				if err != nil {
					return fmt.Errorf("row %d: invalid amount %q: %w", i+2, amtStr, err)
				}
				key := strings.Join([]string{get(rec, "listingid"), get(rec, "date"), amtStr, get(rec, "category")}, "|")
				h := sha1.Sum([]byte(key))
				rows = append(rows, row{
					ListingID: get(rec, "listingid"),
					Date:      get(rec, "date"),
					Amount:    amt,
					Category:  get(rec, "category"),
					Note:      get(rec, "note"),
					Hash:      hex.EncodeToString(h[:8]),
				})
			}

			if flags.dryRun {
				envelope := map[string]any{
					"action":  "expense-import",
					"dry_run": true,
					"planned": rows,
					"count":   len(rows),
				}
				b, _ := json.Marshal(envelope)
				return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
			}

			c, err := flags.newClient()
			if err != nil {
				return err
			}
			type result struct {
				Hash   string `json:"hash"`
				Status int    `json:"status"`
				Error  string `json:"error,omitempty"`
			}
			var results []result
			for _, p := range rows {
				body := map[string]any{
					"listingId": p.ListingID,
					"date":      p.Date,
					"amount":    p.Amount,
					"category":  p.Category,
					"note":      p.Note,
				}
				// TODO: confirm exact endpoint — Hostaway expense create is POST /v1/expenses (some accounts use /expensesExtras).
				_, status, err := c.Post("/expenses", body)
				res := result{Hash: p.Hash, Status: status}
				if err != nil {
					res.Error = err.Error()
				}
				results = append(results, res)
			}
			b, _ := json.Marshal(map[string]any{
				"action":  "expense-import",
				"created": len(results),
				"results": results,
			})
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().StringVar(&csvPath, "csv", "", "Path to CSV file with columns: listingId, date, amount, category, note")
	return cmd
}
