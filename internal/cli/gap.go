// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: gap — vacant date ranges across all listings.

package cli

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

func newGapCmd(flags *rootFlags) *cobra.Command {
	var minNights int
	var windowStr string

	cmd := &cobra.Command{
		Use:         "gap",
		Short:       "Find vacant date ranges of at least N nights across all listings in the next 90 days, ranked by lost-revenue estimate.",
		Example:     "  hostaway-pp-cli gap --min-nights 3 --window 90d --json",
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

			listings, err := listAsMaps(s, "listings")
			if err != nil {
				return err
			}
			if len(listings) == 0 {
				emptyStoreHint(cmd.ErrOrStderr(), "listings")
				return nil
			}
			reservations, _ := listAsMaps(s, "reservations")

			today := time.Now().UTC().Truncate(24 * time.Hour)
			end := today.Add(window)

			// Build per-listing occupancy bitmap (set of YYYY-MM-DD strings).
			occByListing := map[string]map[string]bool{}
			for _, r := range reservations {
				lid := strField(r, "listingMapId", "listingId")
				if lid == "" {
					continue
				}
				arr, err := parseDate(strField(r, "arrivalDate", "checkInDate"))
				if err != nil {
					continue
				}
				dep, err := parseDate(strField(r, "departureDate", "checkOutDate"))
				if err != nil {
					continue
				}
				if occByListing[lid] == nil {
					occByListing[lid] = map[string]bool{}
				}
				for d := arr; d.Before(dep); d = d.AddDate(0, 0, 1) {
					occByListing[lid][d.Format("2006-01-02")] = true
				}
			}

			type row struct {
				ListingID           string  `json:"listingId"`
				ListingName         string  `json:"listingName"`
				StartDate           string  `json:"startDate"`
				EndDate             string  `json:"endDate"`
				Nights              int     `json:"nights"`
				BaseDailyPrice      float64 `json:"baseDailyPrice"`
				LostRevenueEstimate float64 `json:"lostRevenueEstimate"`
			}
			rows := []row{}
			for _, l := range listings {
				lid := strField(l, "id")
				if lid == "" {
					continue
				}
				name := strField(l, "name", "address")
				price := numField(l, "price", "basePrice", "dailyPrice")
				occ := occByListing[lid]

				var runStart *time.Time
				flush := func(curr time.Time) {
					if runStart == nil {
						return
					}
					nights := int(curr.Sub(*runStart).Hours() / 24)
					if nights >= minNights {
						rows = append(rows, row{
							ListingID:           lid,
							ListingName:         name,
							StartDate:           runStart.Format("2006-01-02"),
							EndDate:             curr.Format("2006-01-02"),
							Nights:              nights,
							BaseDailyPrice:      price,
							LostRevenueEstimate: price * float64(nights),
						})
					}
					runStart = nil
				}
				for d := today; d.Before(end); d = d.AddDate(0, 0, 1) {
					key := d.Format("2006-01-02")
					if occ[key] {
						flush(d)
					} else if runStart == nil {
						x := d
						runStart = &x
					}
				}
				flush(end)
			}
			sort.Slice(rows, func(i, j int) bool {
				return rows[i].LostRevenueEstimate > rows[j].LostRevenueEstimate
			})
			b, _ := json.Marshal(rows)
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().IntVar(&minNights, "min-nights", 3, "Minimum vacant nights to report a gap")
	cmd.Flags().StringVar(&windowStr, "window", "90d", "Lookahead window (e.g. 30d, 90d)")
	return cmd
}
