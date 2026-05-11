// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: review-pulse — per-listing review aggregates.

package cli

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

func newReviewPulseCmd(flags *rootFlags) *cobra.Command {
	var windowStr string
	var threshold float64

	cmd := &cobra.Command{
		Use:         "review-pulse",
		Short:       "Aggregate review scores per listing over a window with min, max, average, and count below threshold.",
		Example:     "  hostaway-pp-cli review-pulse --window 90d --json",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			window, err := parseWindow(windowStr)
			if err != nil {
				return err
			}

			s, err := openLocalStore(cmd.Context())
			if err != nil {
				return err
			}
			defer s.Close()
			reviews, err := listAsMaps(s, "reviews")
			if err != nil {
				return err
			}
			if len(reviews) == 0 {
				emptyStoreHint(cmd.ErrOrStderr(), "reviews")
				return nil
			}
			listings, _ := listAsMaps(s, "listings")
			listingNameByID := map[string]string{}
			for _, l := range listings {
				if id := strField(l, "id"); id != "" {
					listingNameByID[id] = strField(l, "name", "address")
				}
			}

			cutoff := time.Now().UTC().Add(-window)
			type agg struct {
				count          int
				sum            float64
				min            float64
				max            float64
				belowThreshold int
			}
			byListing := map[string]*agg{}
			for _, rv := range reviews {
				createdStr := strField(rv, "created", "createdAt", "insertedOn")
				if createdStr != "" {
					if t, err := time.Parse(time.RFC3339, createdStr); err == nil {
						if t.Before(cutoff) {
							continue
						}
					} else if t, err := time.Parse("2006-01-02 15:04:05", createdStr); err == nil {
						if t.Before(cutoff) {
							continue
						}
					} else if t, err := parseDate(createdStr); err == nil {
						if t.Before(cutoff) {
							continue
						}
					}
				}
				lid := strField(rv, "listingMapId", "listingId")
				rating := numField(rv, "rating", "overallRating")
				if rating == 0 {
					continue
				}
				a := byListing[lid]
				if a == nil {
					a = &agg{min: rating, max: rating}
					byListing[lid] = a
				}
				a.count++
				a.sum += rating
				if rating < a.min {
					a.min = rating
				}
				if rating > a.max {
					a.max = rating
				}
				if rating < threshold {
					a.belowThreshold++
				}
			}

			type row struct {
				ListingID           string  `json:"listingId"`
				ListingName         string  `json:"listingName"`
				ReviewCount         int     `json:"reviewCount"`
				AvgRating           float64 `json:"avgRating"`
				MinRating           float64 `json:"minRating"`
				MaxRating           float64 `json:"maxRating"`
				BelowThresholdCount int     `json:"belowThresholdCount"`
			}
			rows := []row{}
			for lid, a := range byListing {
				avg := 0.0
				if a.count > 0 {
					avg = a.sum / float64(a.count)
				}
				rows = append(rows, row{
					ListingID:           lid,
					ListingName:         listingNameByID[lid],
					ReviewCount:         a.count,
					AvgRating:           avg,
					MinRating:           a.min,
					MaxRating:           a.max,
					BelowThresholdCount: a.belowThreshold,
				})
			}
			sort.Slice(rows, func(i, j int) bool {
				return rows[i].AvgRating < rows[j].AvgRating
			})
			b, _ := json.Marshal(rows)
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().StringVar(&windowStr, "window", "90d", "Window for review aggregation (e.g. 30d, 90d)")
	cmd.Flags().Float64Var(&threshold, "threshold", 8, "Reviews below this rating count as 'below threshold' (Hostaway scale 0-10)")
	return cmd
}
