// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: inbox-triage — unanswered guest messages ranked by arrival urgency.

package cli

import (
	"encoding/json"
	"math"
	"sort"
	"time"

	"github.com/spf13/cobra"
)

func newInboxTriageCmd(flags *rootFlags) *cobra.Command {
	var staleHours int

	cmd := &cobra.Command{
		Use:         "inbox-triage",
		Short:       "List conversations with unanswered guest messages older than N hours, ranked by how soon the guest arrives.",
		Example:     "  hostaway-pp-cli inbox-triage --stale-hours 12 --json --select listingName,guestName,lastMessageHoursAgo,arrivalDateDelta",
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

			conversations, err := listAsMaps(s, "conversations")
			if err != nil {
				return err
			}
			if len(conversations) == 0 {
				emptyStoreHint(cmd.ErrOrStderr(), "conversations")
				return nil
			}

			reservations, _ := listAsMaps(s, "reservations")
			resvByID := map[string]map[string]any{}
			for _, r := range reservations {
				if id := strField(r, "id", "reservationId"); id != "" {
					resvByID[id] = r
				}
			}
			listings, _ := listAsMaps(s, "listings")
			listingNameByID := map[string]string{}
			for _, l := range listings {
				if id := strField(l, "id"); id != "" {
					listingNameByID[id] = strField(l, "name", "address")
				}
			}

			now := time.Now().UTC()
			today := now.Truncate(24 * time.Hour)
			threshold := time.Duration(staleHours) * time.Hour

			type row struct {
				ConversationID      string `json:"conversationId"`
				ListingName         string `json:"listingName"`
				GuestName           string `json:"guestName"`
				LastMessageHoursAgo int    `json:"lastMessageHoursAgo"`
				LastMessageDate     string `json:"lastMessageDate"`
				ArrivalDateDelta    int    `json:"arrivalDateDelta"`
				ReservationID       string `json:"reservationId"`
			}
			rows := []row{}
			for _, c := range conversations {
				lastStr := strField(c, "lastMessageDate", "lastMessageReceivedDate")
				if lastStr == "" {
					continue
				}
				last, err := time.Parse(time.RFC3339, lastStr)
				if err != nil {
					if t, err2 := time.Parse("2006-01-02 15:04:05", lastStr); err2 == nil {
						last = t
					} else if t, err2 := parseDate(lastStr); err2 == nil {
						last = t
					} else {
						continue
					}
				}
				age := now.Sub(last)
				if age < threshold {
					continue
				}
				rid := strField(c, "reservationId")
				lid := strField(c, "listingMapId", "listingId")
				guestName := strField(c, "guestName", "recipientName")
				arrivalDelta := math.MaxInt32
				if r, ok := resvByID[rid]; ok {
					if guestName == "" {
						guestName = strField(r, "guestName")
					}
					if lid == "" {
						lid = strField(r, "listingMapId")
					}
					if a, err := parseDate(strField(r, "arrivalDate", "checkInDate")); err == nil {
						arrivalDelta = int(a.Sub(today).Hours() / 24)
					}
				}
				rows = append(rows, row{
					ConversationID:      strField(c, "id", "conversationId"),
					ListingName:         listingNameByID[lid],
					GuestName:           guestName,
					LastMessageHoursAgo: int(age.Hours()),
					LastMessageDate:     lastStr,
					ArrivalDateDelta:    arrivalDelta,
					ReservationID:       rid,
				})
			}
			sort.Slice(rows, func(i, j int) bool {
				if rows[i].ArrivalDateDelta != rows[j].ArrivalDateDelta {
					return rows[i].ArrivalDateDelta < rows[j].ArrivalDateDelta
				}
				return rows[i].LastMessageHoursAgo > rows[j].LastMessageHoursAgo
			})
			b, _ := json.Marshal(rows)
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().IntVar(&staleHours, "stale-hours", 12, "Only include conversations whose last message is older than this many hours")
	return cmd
}
