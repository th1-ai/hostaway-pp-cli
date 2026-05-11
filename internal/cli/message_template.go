// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Novel command: message-template — templated bulk message send.

package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// renderSimpleTemplate substitutes {{key}} (and {{ key }}) placeholders in tmpl
// with values from ctx. Missing keys are left as-is.
func renderSimpleTemplate(tmpl string, ctx map[string]string) string {
	out := tmpl
	for k, v := range ctx {
		out = strings.ReplaceAll(out, "{{"+k+"}}", v)
		out = strings.ReplaceAll(out, "{{ "+k+" }}", v)
	}
	return out
}

func newMessageTemplateCmd(flags *rootFlags) *cobra.Command {
	var filterExpr, tmplPath string

	cmd := &cobra.Command{
		Use:     "message-template",
		Short:   "Send a templated message to every conversation matching a filter, with a dry-run preview before any message hits the wire.",
		Example: "  hostaway-pp-cli message-template --filter \"arrival=tomorrow\" --template welcome.md --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if filterExpr == "" {
				return fmt.Errorf("--filter is required (e.g. arrival=tomorrow)")
			}
			if tmplPath == "" {
				return fmt.Errorf("--template FILE is required")
			}
			rawTmpl, err := os.ReadFile(tmplPath)
			if err != nil {
				return fmt.Errorf("reading template: %w", err)
			}
			tmplBody := string(rawTmpl)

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
			conversations, _ := listAsMaps(s, "conversations")
			listings, _ := listAsMaps(s, "listings")
			listingNameByID := map[string]string{}
			for _, l := range listings {
				if id := strField(l, "id"); id != "" {
					listingNameByID[id] = strField(l, "name", "address")
				}
			}
			convByResv := map[string]map[string]any{}
			for _, c := range conversations {
				if rid := strField(c, "reservationId"); rid != "" {
					convByResv[rid] = c
				}
			}

			// Parse filter "key=value" (single predicate; v1 limitation).
			fparts := strings.SplitN(filterExpr, "=", 2)
			if len(fparts) != 2 {
				return fmt.Errorf("invalid --filter %q (expected key=value)", filterExpr)
			}
			fkey, fval := strings.TrimSpace(fparts[0]), strings.TrimSpace(fparts[1])
			today := time.Now().UTC().Truncate(24 * time.Hour)
			tomorrow := today.AddDate(0, 0, 1)

			matches := func(r map[string]any) bool {
				switch fkey {
				case "arrival":
					arr, err := parseDate(strField(r, "arrivalDate", "checkInDate"))
					if err != nil {
						return false
					}
					switch fval {
					case "today":
						return arr.Equal(today)
					case "tomorrow":
						return arr.Equal(tomorrow)
					default:
						want, err := parseDate(fval)
						if err != nil {
							return false
						}
						return arr.Equal(want)
					}
				case "status":
					return strField(r, "status") == fval
				default:
					return false
				}
			}

			type plan struct {
				ConversationID string `json:"conversationId"`
				ReservationID  string `json:"reservationId"`
				GuestName      string `json:"guestName"`
				ListingName    string `json:"listingName"`
				RenderedBody   string `json:"renderedBody"`
			}
			var plans []plan
			for _, r := range reservations {
				if !matches(r) {
					continue
				}
				rid := strField(r, "id", "reservationId")
				conv, ok := convByResv[rid]
				if !ok {
					continue
				}
				lid := strField(r, "listingMapId", "listingId")
				ctx := map[string]string{
					"guestName":   strField(r, "guestName"),
					"arrivalDate": strField(r, "arrivalDate", "checkInDate"),
					"listingName": listingNameByID[lid],
				}
				rendered := renderSimpleTemplate(tmplBody, ctx)
				plans = append(plans, plan{
					ConversationID: strField(conv, "id", "conversationId"),
					ReservationID:  rid,
					GuestName:      ctx["guestName"],
					ListingName:    listingNameByID[lid],
					RenderedBody:   rendered,
				})
			}

			if flags.dryRun || os.Getenv("HOSTAWAY_PP_FORCE_DRYRUN") != "" {
				envelope := map[string]any{
					"action":  "message-template",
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
				ConversationID string `json:"conversationId"`
				Status         int    `json:"status"`
				Error          string `json:"error,omitempty"`
			}
			var results []result
			for _, p := range plans {
				path := fmt.Sprintf("/conversations/%s/messages", p.ConversationID)
				body := map[string]any{
					"body":              p.RenderedBody,
					"isIncoming":        0,
					"communicationType": "channel",
				}
				_, status, err := c.Post(path, body)
				r := result{ConversationID: p.ConversationID, Status: status}
				if err != nil {
					r.Error = err.Error()
				}
				results = append(results, r)
			}
			b, _ := json.Marshal(map[string]any{
				"action":  "message-template",
				"sent":    len(results),
				"results": results,
			})
			return printOutputWithFlags(cmd.OutOrStdout(), b, flags)
		},
	}
	cmd.Flags().StringVar(&filterExpr, "filter", "", "Filter expression, e.g. 'arrival=tomorrow' or 'status=confirmed'")
	cmd.Flags().StringVar(&tmplPath, "template", "", "Path to template file (supports {{guestName}}, {{arrivalDate}}, {{listingName}})")
	return cmd
}
