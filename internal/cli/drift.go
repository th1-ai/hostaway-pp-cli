// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: drift — cross-channel price parity drift.

package cli

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

// drift assumes each entry in calendar_days has a `date`, a `listingMapId`,
// and either a `channelPrices` map ({channelName: price}) or a flat
// `dailyPrice` per row. When only `channelListingsMap` is available on
// listings, each entry is treated as carrying a `dailyPrice` snapshot.
//
// If the local store contains neither calendar_days nor per-channel prices,
// the command emits an empty result with a note on stderr explaining the
// assumption rather than guessing wrong numbers.

func newDriftCmd(flags *rootFlags) *cobra.Command {
	var windowStr string
	var thresholdStr string

	cmd := &cobra.Command{
		Use:         "drift",
		Short:       "Surface every (listing, date) where prices have drifted between Airbnb, Booking.com, VRBO, and Expedia, ranked by missed revenue.",
		Example:     "  hostaway-pp-cli drift --window 60d --threshold 5% --json",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}

			window, err := parseWindow(windowStr)
			if err != nil {
				return err
			}
			threshold, err := parsePercent(thresholdStr)
			if err != nil {
				return err
			}

			s, err := openLocalStore(cmd.Context())
			if err != nil {
				return err
			}
			defer s.Close()

			// Prefer calendar_days; fall back to listings' channelListingsMap.
			cal, _ := listAsMaps(s, "calendar_days")
			listings, _ := listAsMaps(s, "listings")
			if len(cal) == 0 && len(listings) == 0 {
				emptyStoreHint(cmd.ErrOrStderr(), "calendar_days or listings")
				return nil
			}
			listingNameByID := map[string]string{}
			for _, l := range listings {
				id := strField(l, "id")
				if id != "" {
					listingNameByID[id] = strField(l, "name", "address")
				}
			}

			today := time.Now().UTC().Truncate(24 * time.Hour)
			end := today.Add(window)

			type channelPrice struct {
				Name  string  `json:"name"`
				Price float64 `json:"price"`
			}
			type row struct {
				ListingID             string         `json:"listingId"`
				ListingName           string         `json:"listingName"`
				Date                  string         `json:"date"`
				Channels              []channelPrice `json:"channels"`
				SpreadPercent         float64        `json:"spreadPercent"`
				MissedRevenueEstimate float64        `json:"missedRevenueEstimate"`
			}
			rows := []row{}

			// Path 1: calendar_days has per-channel prices.
			for _, c := range cal {
				dateStr := strField(c, "date")
				d, err := parseDate(dateStr)
				if err != nil || d.Before(today) || d.After(end) {
					continue
				}
				lid := strField(c, "listingMapId", "listingId")
				cps, ok := c["channelPrices"].(map[string]any)
				if !ok {
					continue
				}
				var prices []channelPrice
				for name, v := range cps {
					if f, ok := v.(float64); ok {
						prices = append(prices, channelPrice{Name: name, Price: f})
					}
				}
				if len(prices) < 2 {
					continue
				}
				min, max := prices[0].Price, prices[0].Price
				sum := 0.0
				for _, p := range prices {
					if p.Price < min {
						min = p.Price
					}
					if p.Price > max {
						max = p.Price
					}
					sum += p.Price
				}
				mean := sum / float64(len(prices))
				if mean == 0 {
					continue
				}
				spread := (max - min) / mean
				if spread < threshold {
					continue
				}
				rows = append(rows, row{
					ListingID:             lid,
					ListingName:           listingNameByID[lid],
					Date:                  dateStr,
					Channels:              prices,
					SpreadPercent:         spread * 100,
					MissedRevenueEstimate: max - min,
				})
			}

			// Path 2: listings' channelListingsMap snapshot — single-date
			// approximation. Each entry assumed to carry a dailyPrice field.
			if len(rows) == 0 {
				for _, l := range listings {
					lid := strField(l, "id")
					clm, ok := l["channelListingsMap"].([]any)
					if !ok || len(clm) < 2 {
						continue
					}
					var prices []channelPrice
					for _, ent := range clm {
						m, ok := ent.(map[string]any)
						if !ok {
							continue
						}
						name := strField(m, "channelName", "channelId")
						price := numField(m, "dailyPrice", "price")
						if price > 0 {
							prices = append(prices, channelPrice{Name: name, Price: price})
						}
					}
					if len(prices) < 2 {
						continue
					}
					min, max := prices[0].Price, prices[0].Price
					sum := 0.0
					for _, p := range prices {
						if p.Price < min {
							min = p.Price
						}
						if p.Price > max {
							max = p.Price
						}
						sum += p.Price
					}
					mean := sum / float64(len(prices))
					if mean == 0 {
						continue
					}
					spread := (max - min) / mean
					if spread < threshold {
						continue
					}
					rows = append(rows, row{
						ListingID:             lid,
						ListingName:           listingNameByID[lid],
						Date:                  today.Format("2006-01-02"),
						Channels:              prices,
						SpreadPercent:         spread * 100,
						MissedRevenueEstimate: max - min,
					})
				}
			}

			sortKey, _ := cmd.Flags().GetString("sort")
			limit, _ := cmd.Flags().GetInt("limit")
			sortField, sortDir := parseSortKey(sortKey, "missedRevenue", "desc")
			sort.Slice(rows, func(i, j int) bool {
				var a, b float64
				switch sortField {
				case "spreadPercent":
					a, b = rows[i].SpreadPercent, rows[j].SpreadPercent
				case "date":
					if sortDir == "asc" {
						return rows[i].Date < rows[j].Date
					}
					return rows[i].Date > rows[j].Date
				default:
					a, b = rows[i].MissedRevenueEstimate, rows[j].MissedRevenueEstimate
				}
				if sortDir == "asc" {
					return a < b
				}
				return a > b
			})
			if limit > 0 && len(rows) > limit {
				rows = rows[:limit]
			}
			out, _ := json.Marshal(rows)
			return printOutputWithFlags(cmd.OutOrStdout(), out, flags)
		},
	}
	cmd.Flags().StringVar(&windowStr, "window", "60d", "Lookahead window (e.g. 30d, 60d, 90d)")
	cmd.Flags().StringVar(&thresholdStr, "threshold", "5%", "Drift threshold as percent (e.g. 5%)")
	var sortFlag string
	var limitFlag int
	cmd.Flags().StringVar(&sortFlag, "sort", "missedRevenue:desc", "Sort key:direction (missedRevenue, spreadPercent, date) and asc|desc")
	cmd.Flags().IntVar(&limitFlag, "limit", 0, "Cap result rows; 0 means no cap")
	return cmd
}
