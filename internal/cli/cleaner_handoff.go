// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: cleaner-handoff — turnover schedule between back-to-back reservations.

package cli

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

func newCleanerHandoffCmd(flags *rootFlags) *cobra.Command {
	var days int

	cmd := &cobra.Command{
		Use:         "cleaner-handoff",
		Short:       "For each reservation in the next 7 days, emit checkout date, next arrival date, turnover hours, assigned task id, and task status.",
		Example:     "  hostaway-pp-cli cleaner-handoff --days 7 --json",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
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
			listings, _ := listAsMaps(s, "listings")
			listingNameByID := map[string]string{}
			for _, l := range listings {
				if id := strField(l, "id"); id != "" {
					listingNameByID[id] = strField(l, "name", "address")
				}
			}
			tasks, _ := listAsMaps(s, "tasks")
			taskByResv := map[string]map[string]any{}
			for _, t := range tasks {
				if rid := strField(t, "reservationId"); rid != "" {
					taskByResv[rid] = t
				}
			}

			// Group reservations by listing and sort by arrival.
			byListing := map[string][]map[string]any{}
			for _, r := range reservations {
				lid := strField(r, "listingMapId", "listingId")
				byListing[lid] = append(byListing[lid], r)
			}
			for _, rs := range byListing {
				sort.Slice(rs, func(i, j int) bool {
					return strField(rs[i], "arrivalDate", "checkInDate") < strField(rs[j], "arrivalDate", "checkInDate")
				})
			}

			today := time.Now().UTC().Truncate(24 * time.Hour)
			horizon := today.AddDate(0, 0, days)

			type row struct {
				ListingID       string  `json:"listingId"`
				ListingName     string  `json:"listingName"`
				CheckoutDate    string  `json:"checkoutDate"`
				NextArrivalDate string  `json:"nextArrivalDate"`
				TurnoverHours   float64 `json:"turnoverHours"`
				AssignedTaskID  string  `json:"assignedTaskId"`
				TaskStatus      string  `json:"taskStatus"`
			}
			rows := []row{}
			for lid, rs := range byListing {
				for i := 0; i < len(rs)-1; i++ {
					depStr := strField(rs[i], "departureDate", "checkOutDate")
					arrStr := strField(rs[i+1], "arrivalDate", "checkInDate")
					dep, err := parseDate(depStr)
					if err != nil {
						continue
					}
					arr, err := parseDate(arrStr)
					if err != nil {
						continue
					}
					if arr.Before(today) || arr.After(horizon) {
						continue
					}
					// Cleaning happens between dep@11:00 and arr@15:00.
					depAt := dep.Add(11 * time.Hour)
					arrAt := arr.Add(15 * time.Hour)
					turnover := arrAt.Sub(depAt).Hours()
					nextResvID := strField(rs[i+1], "id", "reservationId")
					var taskID, taskStatus string
					if t, ok := taskByResv[nextResvID]; ok {
						taskID = strField(t, "id")
						taskStatus = strField(t, "status")
					}
					rows = append(rows, row{
						ListingID:       lid,
						ListingName:     listingNameByID[lid],
						CheckoutDate:    depStr,
						NextArrivalDate: arrStr,
						TurnoverHours:   turnover,
						AssignedTaskID:  taskID,
						TaskStatus:      taskStatus,
					})
				}
			}
			sort.Slice(rows, func(i, j int) bool {
				return rows[i].NextArrivalDate < rows[j].NextArrivalDate
			})
			b, _ := json.Marshal(rows)
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().IntVar(&days, "days", 7, "Lookahead in days for the next arrival")
	return cmd
}
