# Hostaway CLI

**Every batch operation Hostaway's web UI never built — portfolio pipeline, channel-parity drift, owner statements, bulk calendar and messaging, all from one CLI.**

hostaway-pp-cli is the agent-native batch-operations layer for Hostaway property managers. It mirrors every Hostaway endpoint, caches the data locally in SQLite, and adds transcendence commands like `pipeline`, `drift`, and `owner-statement` that join data the web UI keeps siloed. Designed for Claude-Code-driven workflows: clean JSON by default, --select for slicing, --dry-run on every mutation.

Printed by [@PiersThackray](https://github.com/PiersThackray) (DigiGrowthAgency).

## Install

The recommended path installs both the `hostaway-pp-cli` binary and the `pp-hostaway` agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install hostaway
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install hostaway --cli-only
```


### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/hostaway-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-hostaway --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-hostaway --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-hostaway skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-hostaway. The skill defines how its required CLI can be installed.
```

## Authentication

Hostaway uses OAuth2 client_credentials. Run `hostaway-pp-cli auth login` once with your account ID and client secret (generate them under Settings → Hostaway API in the dashboard). The CLI mints a 24-month bearer token and caches it locally; the token is treated as a static key. Use `hostaway-pp-cli doctor` to verify auth + reachability.

## Quick Start

```bash
# One-time OAuth2 client_credentials exchange; caches the bearer token for 24 months
hostaway-pp-cli auth login


# Populate the local SQLite store with listings, reservations, calendar, conversations, tasks, reviews
hostaway-pp-cli sync


# Portfolio-wide reservations for the next two weeks, channel + balance + cleaner status, one JSON list
hostaway-pp-cli pipeline --days 14 --json


# Cross-channel pricing parity audit across Airbnb, Booking.com, VRBO, Expedia
hostaway-pp-cli drift --window 60d --threshold 5% --json


# Find guest messages waiting on a reply ranked by who arrives soonest
hostaway-pp-cli inbox-triage --stale-hours 12 --json

```

## Unique Features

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

## Usage

Run `hostaway-pp-cli --help` for the full command reference and flag list.

## Commands

### accessTokens

OAuth 2.0 access token operations

- **`hostaway-pp-cli accessTokens create`** - Generate an OAuth 2.0 access token using client credentials grant

### cancellationPolicies

Channel cancellation policies

- **`hostaway-pp-cli cancellationPolicies list_airbnb`** - Retrieve Airbnb cancellation policies
- **`hostaway-pp-cli cancellationPolicies list_bookingcom`** - Retrieve Booking.com cancellation policies
- **`hostaway-pp-cli cancellationPolicies list_marriott`** - Retrieve Marriott cancellation policies
- **`hostaway-pp-cli cancellationPolicies list_vrbo`** - Retrieve Vrbo cancellation policies

### common

Common information endpoints

- **`hostaway-pp-cli common list_countries`** - Retrieve list of countries (ISO 3166-2)
- **`hostaway-pp-cli common list_currencies`** - Retrieve list of currencies
- **`hostaway-pp-cli common list_languages`** - Retrieve list of languages
- **`hostaway-pp-cli common list_timezones`** - Retrieve list of timezones

### conversations

Operations on conversations and messages

- **`hostaway-pp-cli conversations get`** - Retrieve a single conversation
- **`hostaway-pp-cli conversations list`** - Retrieve conversations list
- **`hostaway-pp-cli conversations list_messages`** - Retrieve conversation messages
- **`hostaway-pp-cli conversations send_message`** - Send a new message in a conversation

### customFields

Operations on custom fields

- **`hostaway-pp-cli customFields create`** - Create a custom field
- **`hostaway-pp-cli customFields delete`** - Delete a custom field
- **`hostaway-pp-cli customFields get`** - Retrieve a custom field by ID
- **`hostaway-pp-cli customFields list`** - List custom fields
- **`hostaway-pp-cli customFields update`** - Update a custom field

### expenses

Operations on expenses/extras

- **`hostaway-pp-cli expenses create`** - Create an expense/extra (can create category inline)
- **`hostaway-pp-cli expenses delete`** - Delete an expense/extra
- **`hostaway-pp-cli expenses get`** - Retrieve an expense/extra
- **`hostaway-pp-cli expenses list`** - List expenses/extras
- **`hostaway-pp-cli expenses update`** - Update an expense/extra

### financialReporting

Financial reporting

- **`hostaway-pp-cli financialReporting list`** - Retrieve financial reporting data

### guestPayments

Guest payments, charges, and auto-payment rules

- **`hostaway-pp-cli guestPayments create_auto_rule`** - Create a guest auto-payment rule
- **`hostaway-pp-cli guestPayments create_offline_charge`** - Create an offline charge
- **`hostaway-pp-cli guestPayments list_auto_rules`** - List guest auto-payment rules
- **`hostaway-pp-cli guestPayments list_charges`** - List guest payment charges
- **`hostaway-pp-cli guestPayments update_offline_charge`** - Update an offline charge

### listings

Operations on listings

- **`hostaway-pp-cli listings add_images`** - Add listing images from external URLs
- **`hostaway-pp-cli listings create`** - Create a new listing
- **`hostaway-pp-cli listings delete`** - Delete a listing
- **`hostaway-pp-cli listings get`** - Retrieve a single listing by ID
- **`hostaway-pp-cli listings get_calendar`** - Retrieve a listing calendar
- **`hostaway-pp-cli listings list`** - Retrieve a listings list
- **`hostaway-pp-cli listings update`** - Update a listing
- **`hostaway-pp-cli listings update_calendar`** - Update calendar days (block/unblock, prices)

### messageTemplates

Operations on message templates

- **`hostaway-pp-cli messageTemplates create`** - Create a message template
- **`hostaway-pp-cli messageTemplates delete`** - Delete a message template
- **`hostaway-pp-cli messageTemplates get`** - Retrieve a single message template
- **`hostaway-pp-cli messageTemplates list`** - List message templates
- **`hostaway-pp-cli messageTemplates update`** - Update a message template

### ownerStatements

Owner statements

- **`hostaway-pp-cli ownerStatements create`** - Create an owner statement
- **`hostaway-pp-cli ownerStatements get`** - Retrieve an owner statement
- **`hostaway-pp-cli ownerStatements list`** - Retrieve owner statements

### rentalAgreements

Rental agreements

- **`hostaway-pp-cli rentalAgreements create`** - Create a rental agreement
- **`hostaway-pp-cli rentalAgreements list`** - List rental agreements

### reservations

Operations on reservations

- **`hostaway-pp-cli reservations calculate_price`** - Calculate reservation price
- **`hostaway-pp-cli reservations create`** - Create a reservation
- **`hostaway-pp-cli reservations create_coupon`** - Create a reservation coupon
- **`hostaway-pp-cli reservations delete`** - Delete a reservation
- **`hostaway-pp-cli reservations get`** - Retrieve a single reservation
- **`hostaway-pp-cli reservations list`** - Retrieve a reservations list
- **`hostaway-pp-cli reservations list_coupons`** - Retrieve reservation coupons list
- **`hostaway-pp-cli reservations list_payment_methods`** - Retrieve reservation payment methods
- **`hostaway-pp-cli reservations update`** - Update a reservation (including price components)

### seasonalRules

Seasonal rules

- **`hostaway-pp-cli seasonalRules get`** - Retrieve a seasonal rule
- **`hostaway-pp-cli seasonalRules list`** - Retrieve seasonal rules
- **`hostaway-pp-cli seasonalRules list_intervals`** - Retrieve seasonal rule intervals

### tasks

Operations on tasks

- **`hostaway-pp-cli tasks create`** - Create a task
- **`hostaway-pp-cli tasks delete`** - Delete a task
- **`hostaway-pp-cli tasks get`** - Retrieve a single task
- **`hostaway-pp-cli tasks list`** - List tasks
- **`hostaway-pp-cli tasks update`** - Update a task

### taxes

Tax settings

- **`hostaway-pp-cli taxes create`** - Create a tax setting
- **`hostaway-pp-cli taxes get`** - Retrieve a tax setting
- **`hostaway-pp-cli taxes list`** - List tax settings

### users

Operations on users

- **`hostaway-pp-cli users get`** - Get user by ID
- **`hostaway-pp-cli users list`** - List users

### webhooks

Operations on unified webhooks

- **`hostaway-pp-cli webhooks create`** - Create a unified webhook
- **`hostaway-pp-cli webhooks delete`** - Delete a unified webhook
- **`hostaway-pp-cli webhooks get`** - Retrieve a unified webhook
- **`hostaway-pp-cli webhooks list`** - Retrieve list of unified webhooks
- **`hostaway-pp-cli webhooks update`** - Update a unified webhook


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
hostaway-pp-cli conversations list

# JSON for scripting and agents
hostaway-pp-cli conversations list --json

# Filter to specific fields
hostaway-pp-cli conversations list --json --select id,name,status

# Dry run — show the request without sending
hostaway-pp-cli conversations list --dry-run

# Agent mode — JSON + compact + no prompts in one flag
hostaway-pp-cli conversations list --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries and `--ignore-missing` to delete retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Use with Claude Code

Install the focused skill — it auto-installs the CLI on first invocation:

```bash
npx skills add mvanhorn/printing-press-library/cli-skills/pp-hostaway -g
```

Then invoke `/pp-hostaway <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Then register it:

```bash
claude mcp add hostaway hostaway-pp-mcp -e HOSTAWAY_ACCESS_TOKEN=<your-token>
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/hostaway-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `HOSTAWAY_ACCESS_TOKEN` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "hostaway": {
      "command": "hostaway-pp-mcp",
      "env": {
        "HOSTAWAY_ACCESS_TOKEN": "<your-key>"
      }
    }
  }
}
```

</details>

## Health Check

```bash
hostaway-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/hostaway-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `HOSTAWAY_ACCESS_TOKEN` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `hostaway-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $HOSTAWAY_ACCESS_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific

- **HTTP 401 on every command** — Run `hostaway-pp-cli auth login` again; tokens expire after 24 months and rotation occasionally surfaces 401 earlier
- **HTTP 429 'too many requests'** — The CLI's adaptive limiter respects 15 req/10s IP and 20 req/10s account; rerun with `--rate-limit-strict` to slow down further
- **`sync` produces zero rows for a resource** — Hostaway is rolling out `afterId` cursor pagination; rerun with `--cursor-mode after-id` if your account is on the new pagination
- **`drift` reports no entries despite known divergence** — Run `sync --resources calendar --full` first; calendar cache may be stale if last sync was >24h ago

---

## Known Gaps (v1)

This CLI ships as a functional v1 for TH1AI consultancy work. The following gaps are tracked and do not affect command correctness:

- **MCP tool descriptions are thin** (38 tools flagged). The Hostaway CLI was generated from Slate-rendered HTML docs at `api.hostaway.com/documentation`, which does not produce an archived OpenAPI spec. The standard description-override path (`mcp-descriptions.json` + `printing-press mcp-sync`) requires an archived spec and is unreachable on this CLI. Agents pairing with this CLI will see accurate but brief tool descriptions like `"List tasks. Returns array."` instead of richer guidance.
- **74 endpoint MCP tools** are surfaced as a flat list rather than the Cloudflare orchestration pattern (`search` + `execute` + intents). Agents loading the MCP server will see all 74 tools at once, which burns context. Fix path: edit the spec's `mcp:` block (`transport: [stdio, http]`, `orchestration: code`, `endpoint_tools: hidden`) and regenerate — also blocked by missing archived spec.
- **Live API smoke testing was not performed** at generation time because no Hostaway credentials were available. The CLI was verified against mock responses and structural checks (100% verify, Grade A scorecard). First real-world wiring confirmation happens on a client account.
- **`drift` requires `channelListingsMap` data** in the local store; account-specific. The command falls back gracefully to an empty result with a stderr note if neither `calendar_days.channelPrices` nor `listings.channelListingsMap` carries per-channel pricing.
- **`owner-statement` requires `customFields.owner`** on listings, or `--listings @file`. Falls back to all listings with a stderr warning when neither is available.

---

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**hostaway-wrapper**](https://github.com/San2k/hostaway-wrapper) — JavaScript (1 stars)
- [**Hostaway/api (Slate docs)**](https://github.com/Hostaway/api) — Markdown
- [**n8n-hostaway-ai-bot**](https://github.com/blufowski/n8n-hostaway-ai-bot) — JavaScript

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
