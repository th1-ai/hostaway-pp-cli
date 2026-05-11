// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: owner-statement — monthly owner reconciliation.

package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func newOwnerStatementCmd(flags *rootFlags) *cobra.Command {
	var owner string
	var month string
	var listingsArg string
	var managerFeePct float64

	cmd := &cobra.Command{
		Use:         "owner-statement",
		Short:       "Render a clean reconciliation for one owner over a date range with reservations, channel fees, extras, expenses, and a configurable manager fee.",
		Example:     "  hostaway-pp-cli owner-statement --owner \"Jones\" --month 2026-04 --json",
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if month == "" {
				return fmt.Errorf("--month YYYY-MM is required")
			}
			start, err := time.Parse("2006-01", month)
			if err != nil {
				return fmt.Errorf("invalid --month %q: %w", month, err)
			}
			end := start.AddDate(0, 1, 0)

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

			// Build the set of listingIds owned by `--owner` or supplied via --listings.
			ownerListings := map[string]map[string]any{}
			if listingsArg != "" {
				ids, err := parseListingsArg(listingsArg)
				if err != nil {
					return err
				}
				for _, l := range listings {
					id := strField(l, "id")
					for _, want := range ids {
						if id == want {
							ownerListings[id] = l
						}
					}
				}
			} else if owner != "" {
				for _, l := range listings {
					cf, _ := l["customFields"].(map[string]any)
					if cf == nil {
						continue
					}
					if strings.EqualFold(strField(cf, "owner"), owner) {
						ownerListings[strField(l, "id")] = l
					}
				}
				if len(ownerListings) == 0 {
					fmt.Fprintf(cmd.ErrOrStderr(), "warning: no listings matched owner %q (customFields.owner not set); falling back to all listings\n", owner)
					for _, l := range listings {
						ownerListings[strField(l, "id")] = l
					}
				}
			} else {
				return fmt.Errorf("provide --owner or --listings")
			}

			reservations, _ := listAsMaps(s, "reservations")
			expenses, _ := listAsMaps(s, "expenses")

			type listingBlock struct {
				ListingID     string  `json:"listingId"`
				ListingName   string  `json:"listingName"`
				Reservations  []any   `json:"reservations"`
				TotalRevenue  float64 `json:"totalRevenue"`
				ChannelFees   float64 `json:"channelFees"`
				TotalExpenses float64 `json:"totalExpenses"`
				ManagerFee    float64 `json:"managerFee"`
				NetPayout     float64 `json:"netPayout"`
			}
			out := map[string]any{
				"owner":             owner,
				"month":             month,
				"managerFeePercent": managerFeePct,
			}
			blocks := []listingBlock{}
			var totRev, totFees, totExp, totMgr, totNet float64

			for lid, listing := range ownerListings {
				// Skip listings without an id — they cannot be reconciled
				// against reservations or expenses and would emit an empty
				// stub row that a user could mistake for a real listing.
				if lid == "" {
					continue
				}
				blk := listingBlock{
					ListingID:    lid,
					ListingName:  strField(listing, "name", "address"),
					Reservations: []any{},
				}
				for _, r := range reservations {
					if strField(r, "listingMapId", "listingId") != lid {
						continue
					}
					arr, err := parseDate(strField(r, "arrivalDate", "checkInDate"))
					if err != nil || arr.Before(start) || !arr.Before(end) {
						continue
					}
					blk.Reservations = append(blk.Reservations, r)
					blk.TotalRevenue += numField(r, "totalPrice")
					blk.ChannelFees += numField(r, "channelFee", "channelCommissionAmount")
				}
				for _, e := range expenses {
					if strField(e, "listingMapId", "listingId") != lid {
						continue
					}
					d, err := parseDate(strField(e, "date"))
					if err != nil || d.Before(start) || !d.Before(end) {
						continue
					}
					blk.TotalExpenses += numField(e, "amount")
				}
				blk.ManagerFee = (blk.TotalRevenue - blk.ChannelFees) * (managerFeePct / 100.0)
				blk.NetPayout = blk.TotalRevenue - blk.ChannelFees - blk.TotalExpenses - blk.ManagerFee
				totRev += blk.TotalRevenue
				totFees += blk.ChannelFees
				totExp += blk.TotalExpenses
				totMgr += blk.ManagerFee
				totNet += blk.NetPayout
				blocks = append(blocks, blk)
			}
			out["listings"] = blocks
			out["totals"] = map[string]any{
				"totalRevenue":  totRev,
				"channelFees":   totFees,
				"totalExpenses": totExp,
				"managerFee":    totMgr,
				"netPayout":     totNet,
			}
			b, _ := json.Marshal(out)
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().StringVar(&owner, "owner", "", "Owner name to match against listings[].customFields.owner")
	cmd.Flags().StringVar(&month, "month", "", "Month in YYYY-MM format")
	cmd.Flags().StringVar(&listingsArg, "listings", "", "Comma-separated listing IDs, or @file with one ID per line")
	cmd.Flags().Float64Var(&managerFeePct, "manager-fee-percent", 20, "Manager fee as a percentage of net revenue (after channel fees)")
	return cmd
}

// parseListingsArg parses "1,2,3" or "@file" into a slice of listing IDs.
func parseListingsArg(arg string) ([]string, error) {
	if strings.HasPrefix(arg, "@") {
		f, err := os.Open(arg[1:])
		if err != nil {
			return nil, err
		}
		defer f.Close()
		var ids []string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line != "" && !strings.HasPrefix(line, "#") {
				ids = append(ids, line)
			}
		}
		return ids, sc.Err()
	}
	var ids []string
	for _, p := range strings.Split(arg, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			ids = append(ids, p)
		}
	}
	return ids, nil
}
