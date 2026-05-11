---
name: pp-hostaway
description: "Every batch operation Hostaway's web UI never built — portfolio pipeline, channel-parity drift, owner statements,... Trigger phrases: `what's arriving this week`, `check pricing drift across channels`, `draft replies to unread guests`, `build an owner statement for`, `find calendar gaps in the next month`, `use hostaway`, `run hostaway`."
author: "DigiGrowthAgency"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - hostaway-pp-cli
---

# Hostaway — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `hostaway-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install hostaway --cli-only
   ```
2. Verify: `hostaway-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

This CLI is the agent-native batch-operations layer for Hostaway property managers. It mirrors every Hostaway endpoint, caches the data locally in SQLite, and adds transcendence commands like `pipeline`, `drift`, and `owner-statement` that join data the web UI keeps siloed. Designed for Claude-Code-driven workflows: clean JSON by default, --select for slicing, --dry-run on every mutation.

## When to Use This CLI

Reach for hostaway-pp-cli whenever an agent or user asks a portfolio-wide question that the Hostaway UI forces into per-listing clicks: 'what's arriving this week', 'which listings have drifted prices', 'draft replies to every unread guest', 'reconcile last month's expenses against reservations'. It's the right primitive for any property manager running 5+ listings on Hostaway and any AI-driven operational workflow.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Portfolio analytics
- **`pipeline`** — See every upcoming reservation across all your listings on one screen, with channel, balance, and cleaner status, instead of clicking listing by listing in the Hostaway UI.

  _Reach for this when an agent or user asks 'what's arriving this week' across a multi-listing portfolio — one call, one JSON list, no per-listing iteration._

  ```bash
  hostaway-pp-cli pipeline --days 14 --json --select listingName,guestName,arrivalDate,channelName,balance
  ```
- **`gap`** — Find vacant date ranges of at least N nights across all listings in the next 90 days, ranked by lost-revenue estimate.

  _Use when planning fill-promotions or last-minute distribution; identifies the highest-value gaps first._

  ```bash
  hostaway-pp-cli gap --min-nights 3 --window 90d --json
  ```
- **`channel-mix`** — Report reservation count, revenue, ADR, and cancellation rate per OTA channel over a date range.

  _Monthly review primitive — answers 'which channel is actually paying us' in one call._

  ```bash
  hostaway-pp-cli channel-mix --from 2026-01-01 --to 2026-04-30 --json
  ```
- **`review-pulse`** — Aggregate review scores per listing over a window with min, max, average, and count below threshold.

  _Identifies listings whose reviews are trending down before owners notice._

  ```bash
  hostaway-pp-cli review-pulse --window 90d --json
  ```

### Channel parity
- **`drift`** — Surface every (listing, date) where prices have drifted between Airbnb, Booking.com, VRBO, and Expedia, ranked by missed revenue.

  _When a user reports an Airbnb-vs-Booking pricing discrepancy, this command finds every analogous case in one shot._

  ```bash
  hostaway-pp-cli drift --window 60d --threshold 5% --json
  ```

### Operational triage
- **`inbox-triage`** — List conversations with unanswered guest messages older than N hours, ranked by how soon the guest arrives.

  _Agent-friendly morning-routine primitive: feed straight into a 'draft replies' workflow ranked by who arrives next._

  ```bash
  hostaway-pp-cli inbox-triage --stale-hours 12 --json --select listingName,guestName,lastMessageHoursAgo,arrivalDateDelta
  ```
- **`owner-statement`** — Render a clean reconciliation for one owner over a date range with reservations, channel fees, extras, expenses, and a configurable manager fee.

  _Replaces the monthly PDF-retyping ritual; produces JSON or CSV that drops straight into an owner-specific Excel template._

  ```bash
  hostaway-pp-cli owner-statement --owner "Jones" --month 2026-04 --json
  ```
- **`cleaner-handoff`** — For each reservation in the next 7 days, emit checkout date, next arrival date, turnover hours, assigned task id, and task status.

  _Feeds straight into cleaner-scheduling tools (Turno, Breezeway) or a VA workflow with a single deterministic source of truth._

  ```bash
  hostaway-pp-cli cleaner-handoff --days 7 --json
  ```

### Bulk orchestration
- **`bulk-calendar`** — Apply block, price, or minimum-stay changes across many listings in one command, with a dry-run diff preview before writing.

  _When an agent needs to apply the same calendar policy across a portfolio (renovation block, holiday minStay, seasonal pricing), this is the safe single-call primitive._

  ```bash
  hostaway-pp-cli bulk-calendar --listings @summer.txt --block 2026-07-01..2026-07-05 --dry-run
  ```
- **`message-template`** — Send a templated message to every conversation matching a filter, with a dry-run preview before any message hits the wire.

  _Pre-arrival, post-checkout, review-request workflows fold into one composable command instead of a hand-coded loop._

  ```bash
  hostaway-pp-cli message-template --filter "arrival=tomorrow" --template welcome.md --dry-run
  ```
- **`expense-import`** — Import a CSV of expenses (listingId, date, amount, category, note) and POST each via /v1/expenses with an idempotency guard.

  _Use when reconciling monthly utility, cleaning, or supply bills onto reservations or listings in bulk._

  ```bash
  hostaway-pp-cli expense-import --csv expenses.csv --dry-run
  ```

## Command Reference

**accessTokens** — OAuth 2.0 access token operations

- `hostaway-pp-cli accessTokens` — Generate an OAuth 2.0 access token using client credentials grant

**cancellationPolicies** — Channel cancellation policies

- `hostaway-pp-cli cancellationPolicies list_airbnb` — Retrieve Airbnb cancellation policies
- `hostaway-pp-cli cancellationPolicies list_bookingcom` — Retrieve Booking.com cancellation policies
- `hostaway-pp-cli cancellationPolicies list_marriott` — Retrieve Marriott cancellation policies
- `hostaway-pp-cli cancellationPolicies list_vrbo` — Retrieve Vrbo cancellation policies

**common** — Common information endpoints

- `hostaway-pp-cli common list_countries` — Retrieve list of countries (ISO 3166-2)
- `hostaway-pp-cli common list_currencies` — Retrieve list of currencies
- `hostaway-pp-cli common list_languages` — Retrieve list of languages
- `hostaway-pp-cli common list_timezones` — Retrieve list of timezones

**conversations** — Operations on conversations and messages

- `hostaway-pp-cli conversations get` — Retrieve a single conversation
- `hostaway-pp-cli conversations list` — Retrieve conversations list
- `hostaway-pp-cli conversations list_messages` — Retrieve conversation messages
- `hostaway-pp-cli conversations send_message` — Send a new message in a conversation

**customFields** — Operations on custom fields

- `hostaway-pp-cli customFields create` — Create a custom field
- `hostaway-pp-cli customFields delete` — Delete a custom field
- `hostaway-pp-cli customFields get` — Retrieve a custom field by ID
- `hostaway-pp-cli customFields list` — List custom fields
- `hostaway-pp-cli customFields update` — Update a custom field

**expenses** — Operations on expenses/extras

- `hostaway-pp-cli expenses create` — Create an expense/extra (can create category inline)
- `hostaway-pp-cli expenses delete` — Delete an expense/extra
- `hostaway-pp-cli expenses get` — Retrieve an expense/extra
- `hostaway-pp-cli expenses list` — List expenses/extras
- `hostaway-pp-cli expenses update` — Update an expense/extra

**financialReporting** — Financial reporting

- `hostaway-pp-cli financialReporting` — Retrieve financial reporting data

**guestPayments** — Guest payments, charges, and auto-payment rules

- `hostaway-pp-cli guestPayments create_auto_rule` — Create a guest auto-payment rule
- `hostaway-pp-cli guestPayments create_offline_charge` — Create an offline charge
- `hostaway-pp-cli guestPayments list_auto_rules` — List guest auto-payment rules
- `hostaway-pp-cli guestPayments list_charges` — List guest payment charges
- `hostaway-pp-cli guestPayments update_offline_charge` — Update an offline charge

**listings** — Operations on listings

- `hostaway-pp-cli listings add_images` — Add listing images from external URLs
- `hostaway-pp-cli listings create` — Create a new listing
- `hostaway-pp-cli listings delete` — Delete a listing
- `hostaway-pp-cli listings get` — Retrieve a single listing by ID
- `hostaway-pp-cli listings get_calendar` — Retrieve a listing calendar
- `hostaway-pp-cli listings list` — Retrieve a listings list
- `hostaway-pp-cli listings update` — Update a listing
- `hostaway-pp-cli listings update_calendar` — Update calendar days (block/unblock, prices)

**messageTemplates** — Operations on message templates

- `hostaway-pp-cli messageTemplates create` — Create a message template
- `hostaway-pp-cli messageTemplates delete` — Delete a message template
- `hostaway-pp-cli messageTemplates get` — Retrieve a single message template
- `hostaway-pp-cli messageTemplates list` — List message templates
- `hostaway-pp-cli messageTemplates update` — Update a message template

**ownerStatements** — Owner statements

- `hostaway-pp-cli ownerStatements create` — Create an owner statement
- `hostaway-pp-cli ownerStatements get` — Retrieve an owner statement
- `hostaway-pp-cli ownerStatements list` — Retrieve owner statements

**rentalAgreements** — Rental agreements

- `hostaway-pp-cli rentalAgreements create` — Create a rental agreement
- `hostaway-pp-cli rentalAgreements list` — List rental agreements

**reservations** — Operations on reservations

- `hostaway-pp-cli reservations calculate_price` — Calculate reservation price
- `hostaway-pp-cli reservations create` — Create a reservation
- `hostaway-pp-cli reservations create_coupon` — Create a reservation coupon
- `hostaway-pp-cli reservations delete` — Delete a reservation
- `hostaway-pp-cli reservations get` — Retrieve a single reservation
- `hostaway-pp-cli reservations list` — Retrieve a reservations list
- `hostaway-pp-cli reservations list_coupons` — Retrieve reservation coupons list
- `hostaway-pp-cli reservations list_payment_methods` — Retrieve reservation payment methods
- `hostaway-pp-cli reservations update` — Update a reservation (including price components)

**seasonalRules** — Seasonal rules

- `hostaway-pp-cli seasonalRules get` — Retrieve a seasonal rule
- `hostaway-pp-cli seasonalRules list` — Retrieve seasonal rules
- `hostaway-pp-cli seasonalRules list_intervals` — Retrieve seasonal rule intervals

**tasks** — Operations on tasks

- `hostaway-pp-cli tasks create` — Create a task
- `hostaway-pp-cli tasks delete` — Delete a task
- `hostaway-pp-cli tasks get` — Retrieve a single task
- `hostaway-pp-cli tasks list` — List tasks
- `hostaway-pp-cli tasks update` — Update a task

**taxes** — Tax settings

- `hostaway-pp-cli taxes create` — Create a tax setting
- `hostaway-pp-cli taxes get` — Retrieve a tax setting
- `hostaway-pp-cli taxes list` — List tax settings

**users** — Operations on users

- `hostaway-pp-cli users get` — Get user by ID
- `hostaway-pp-cli users list` — List users

**webhooks** — Operations on unified webhooks

- `hostaway-pp-cli webhooks create` — Create a unified webhook
- `hostaway-pp-cli webhooks delete` — Delete a unified webhook
- `hostaway-pp-cli webhooks get` — Retrieve a unified webhook
- `hostaway-pp-cli webhooks list` — Retrieve list of unified webhooks
- `hostaway-pp-cli webhooks update` — Update a unified webhook


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
hostaway-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes


### Morning briefing across the portfolio

```bash
hostaway-pp-cli pipeline --days 7 --json --select listingName,guestName,arrivalDate,channelName,balance,cleanerTaskStatus
```

One JSON list of arriving reservations the next 7 days, sliced to the fields a briefing template needs.

### Find the worst pricing drift across channels

```bash
hostaway-pp-cli drift --window 30d --threshold 5% --json --select listingName,date,channels,missedRevenue --sort missedRevenue:desc --limit 20
```

Top 20 (listing, date) pairs where channels disagree most, by missed revenue.

### Bulk pre-arrival message

```bash
hostaway-pp-cli message-template --filter "arrival=tomorrow" --template ./welcome.md --dry-run
```

Preview every welcome message the CLI would send tomorrow; drop `--dry-run` to commit.

### Owner statement for April

```bash
hostaway-pp-cli owner-statement --owner "Jones" --month 2026-04 --json
```

Reconciled JSON statement for one owner; pipe into a custom Excel/PDF template.

### Inbox triage for an agent loop

```bash
hostaway-pp-cli inbox-triage --stale-hours 12 --json --select conversationId,guestName,lastMessageBody,arrivalDateDelta
```

Slice conversations needing reply down to the fields an agent needs to draft a reply; --select avoids loading full message history.

## Auth Setup

Hostaway uses OAuth2 client_credentials. Run `hostaway-pp-cli auth login` once with your account ID and client secret (generate them under Settings → Hostaway API in the dashboard). The CLI mints a 24-month bearer token and caches it locally; the token is treated as a static key. Use `hostaway-pp-cli doctor` to verify auth + reachability.

Run `hostaway-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  hostaway-pp-cli conversations list --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success, and `--ignore-missing` only when a missing delete target should count as success

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal — piped/agent consumers get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
hostaway-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
hostaway-pp-cli feedback --stdin < notes.txt
hostaway-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.hostaway-pp-cli/feedback.jsonl`. They are never POSTed unless `HOSTAWAY_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `HOSTAWAY_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
hostaway-pp-cli profile save briefing --json
hostaway-pp-cli --profile briefing conversations list
hostaway-pp-cli profile list --json
hostaway-pp-cli profile show briefing
hostaway-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `hostaway-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add hostaway-pp-mcp -- hostaway-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which hostaway-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   hostaway-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `hostaway-pp-cli <command> --help`.
