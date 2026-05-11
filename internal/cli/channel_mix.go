// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: channel-mix — per-channel revenue / ADR / cancel-rate report.

package cli

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

func newChannelMixCmd(flags *rootFlags) *cobra.Command {
	var fromStr, toStr string

	cmd := &cobra.Command{
		Use:         "channel-mix",
		Short:       "Report reservation count, revenue, ADR, and cancellation rate per OTA channel over a date range.",
		Example:     "  hostaway-pp-cli channel-mix --from 2026-01-01 --to 2026-04-30 --json",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if fromStr == "" || toStr == "" {
				return fmt.Errorf("--from and --to are required (YYYY-MM-DD)")
			}
			from, err := parseDate(fromStr)
			if err != nil {
				return fmt.Errorf("invalid --from: %w", err)
			}
			to, err := parseDate(toStr)
			if err != nil {
				return fmt.Errorf("invalid --to: %w", err)
			}

			s, err := openLocalStore(cmd.Context())
			if err != nil {
				return err
			}
			defer s.Close()
			reservations, err := listAsMaps(s, "reservations")
			if err != nil {
				return err
			}
			if len(reservations) == 0 {
				emptyStoreHint(cmd.ErrOrStderr(), "reservations")
				return nil
			}

			type agg struct {
				channel     string
				count       int
				revenue     float64
				totalNights float64
				cancelled   int
			}
			byChan := map[string]*agg{}

			for _, r := range reservations {
				arr, err := parseDate(strField(r, "arrivalDate", "checkInDate"))
				if err != nil || arr.Before(from) || arr.After(to) {
					continue
				}
				ch := strField(r, "channelName")
				if ch == "" {
					ch = "(unknown)"
				}
				a := byChan[ch]
				if a == nil {
					a = &agg{channel: ch}
					byChan[ch] = a
				}
				a.count++
				a.revenue += numField(r, "totalPrice")
				dep, derr := parseDate(strField(r, "departureDate", "checkOutDate"))
				if derr == nil {
					nights := dep.Sub(arr).Hours() / 24
					if nights > 0 {
						a.totalNights += nights
					}
				}
				if strField(r, "status") == "cancelled" {
					a.cancelled++
				}
			}
			type row struct {
				ChannelName      string  `json:"channelName"`
				ReservationCount int     `json:"reservationCount"`
				TotalRevenue     float64 `json:"totalRevenue"`
				AverageDailyRate float64 `json:"averageDailyRate"`
				CancellationRate float64 `json:"cancellationRate"`
			}
			rows := []row{}
			for _, a := range byChan {
				adr := 0.0
				if a.totalNights > 0 {
					adr = a.revenue / a.totalNights
				}
				cr := 0.0
				if a.count > 0 {
					cr = float64(a.cancelled) / float64(a.count)
				}
				rows = append(rows, row{
					ChannelName:      a.channel,
					ReservationCount: a.count,
					TotalRevenue:     a.revenue,
					AverageDailyRate: adr,
					CancellationRate: cr,
				})
			}
			sort.Slice(rows, func(i, j int) bool {
				return rows[i].TotalRevenue > rows[j].TotalRevenue
			})
			b, _ := json.Marshal(rows)
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().StringVar(&fromStr, "from", "", "Start date YYYY-MM-DD (inclusive)")
	cmd.Flags().StringVar(&toStr, "to", "", "End date YYYY-MM-DD (inclusive)")
	return cmd
}
