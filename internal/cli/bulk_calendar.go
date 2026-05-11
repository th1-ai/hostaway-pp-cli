// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: bulk-calendar — apply block/price/min-stay across listings.

package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func newBulkCalendarCmd(flags *rootFlags) *cobra.Command {
	var listingsArg string
	var blockRange string
	var price float64
	var minStay int
	var apply bool

	cmd := &cobra.Command{
		Use:     "bulk-calendar",
		Short:   "Apply block, price, or minimum-stay changes across many listings in one command, with a dry-run diff preview before writing.",
		Example: "  hostaway-pp-cli bulk-calendar --listings @summer.txt --block 2026-07-01..2026-07-05 --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if listingsArg == "" {
				return fmt.Errorf("--listings is required (comma-separated IDs or @file)")
			}
			if blockRange == "" {
				return fmt.Errorf("--block FROM..TO is required")
			}
			ids, err := parseListingsArg(listingsArg)
			if err != nil {
				return err
			}
			parts := strings.SplitN(blockRange, "..", 2)
			if len(parts) != 2 {
				return fmt.Errorf("--block must be FROM..TO (got %q)", blockRange)
			}
			from, err := parseDate(parts[0])
			if err != nil {
				return fmt.Errorf("invalid from date: %w", err)
			}
			to, err := parseDate(parts[1])
			if err != nil {
				return fmt.Errorf("invalid to date: %w", err)
			}

			type plan struct {
				ListingID string `json:"listingId"`
				Date      string `json:"date"`
				Body      any    `json:"body"`
				Path      string `json:"path"`
			}
			var plans []plan
			for _, lid := range ids {
				for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
					body := map[string]any{
						"date":        d.Format("2006-01-02"),
						"isAvailable": false,
					}
					if price > 0 {
						body["price"] = price
					}
					if minStay > 0 {
						body["minimumStay"] = minStay
					}
					plans = append(plans, plan{
						ListingID: lid,
						Date:      d.Format("2006-01-02"),
						Body:      body,
						Path:      fmt.Sprintf("/listings/%s/calendar", lid),
					})
				}
			}

			if !apply {
				envelope := map[string]any{
					"action":  "bulk-calendar",
					"dry_run": true,
					"planned": plans,
					"count":   len(plans),
				}
				b, _ := json.Marshal(envelope)
				return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
			}

			c, err := flags.newClient()
			if err != nil {
				return err
			}
			type result struct {
				ListingID string `json:"listingId"`
				Date      string `json:"date"`
				Status    int    `json:"status"`
				Error     string `json:"error,omitempty"`
			}
			var results []result
			for _, p := range plans {
				// TODO: confirm exact method — Hostaway's calendar update is PUT /v1/listings/{id}/calendar
				_, status, err := c.Put(p.Path, p.Body)
				r := result{ListingID: p.ListingID, Date: p.Date, Status: status}
				if err != nil {
					r.Error = err.Error()
				}
				results = append(results, r)
				time.Sleep(50 * time.Millisecond)
			}
			b, _ := json.Marshal(map[string]any{
				"action":  "bulk-calendar",
				"applied": len(results),
				"results": results,
			})
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().StringVar(&listingsArg, "listings", "", "Comma-separated listing IDs, or @file with one per line")
	cmd.Flags().StringVar(&blockRange, "block", "", "Date range FROM..TO (e.g. 2026-07-01..2026-07-05)")
	cmd.Flags().Float64Var(&price, "price", 0, "Override price for blocked dates")
	cmd.Flags().IntVar(&minStay, "min-stay", 0, "Override minimum stay for the date range")
	cmd.Flags().BoolVar(&apply, "apply", false, "Actually write changes; default is dry-run")
	return cmd
}
