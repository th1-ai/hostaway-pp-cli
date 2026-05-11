// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: pipeline — upcoming reservations across all listings.

package cli

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

func newPipelineCmd(flags *rootFlags) *cobra.Command {
	var days int

	cmd := &cobra.Command{
		Use:         "pipeline",
		Short:       "See every upcoming reservation across all your listings on one screen, with channel, balance, and cleaner status, instead of clicking listing by listing in the Hostaway UI.",
		Example:     "  hostaway-pp-cli pipeline --days 14 --json --select listingName,guestName,arrivalDate,channelName,balance",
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
				id := strField(l, "id")
				name := strField(l, "name", "address")
				if id != "" {
					listingNameByID[id] = name
				}
			}

			tasks, _ := listAsMaps(s, "tasks")
			taskStatusByResv := map[string]string{}
			for _, t := range tasks {
				rid := strField(t, "reservationId", "reservation_id")
				if rid != "" {
					taskStatusByResv[rid] = strField(t, "status")
				}
			}

			today := time.Now().UTC().Truncate(24 * time.Hour)
			cutoff := today.AddDate(0, 0, days)

			type row struct {
				ListingID         string  `json:"listingId"`
				ListingName       string  `json:"listingName"`
				GuestName         string  `json:"guestName"`
				ArrivalDate       string  `json:"arrivalDate"`
				DepartureDate     string  `json:"departureDate"`
				ChannelName       string  `json:"channelName"`
				Status            string  `json:"status"`
				TotalPrice        float64 `json:"totalPrice"`
				CleanerTaskStatus string  `json:"cleanerTaskStatus"`
				ReservationID     string  `json:"reservationId"`
			}
			rows := []row{}
			for _, r := range reservations {
				arrStr := strField(r, "arrivalDate", "checkInDate")
				arr, err := parseDate(arrStr)
				if err != nil {
					continue
				}
				if arr.Before(today) || arr.After(cutoff) {
					continue
				}
				lid := strField(r, "listingMapId", "listingId")
				rid := strField(r, "id", "reservationId")
				rows = append(rows, row{
					ListingID:         lid,
					ListingName:       listingNameByID[lid],
					GuestName:         strField(r, "guestName"),
					ArrivalDate:       arrStr,
					DepartureDate:     strField(r, "departureDate", "checkOutDate"),
					ChannelName:       strField(r, "channelName"),
					Status:            strField(r, "status"),
					TotalPrice:        numField(r, "totalPrice"),
					CleanerTaskStatus: taskStatusByResv[rid],
					ReservationID:     rid,
				})
			}
			sort.Slice(rows, func(i, j int) bool {
				return rows[i].ArrivalDate < rows[j].ArrivalDate
			})

			b, _ := json.Marshal(rows)
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().IntVar(&days, "days", 14, "Window in days to look ahead")
	return cmd
}
