[![Rk Mcp on AI Agents Listing](https://aiagentslisting.com/rk-mcp/badge.svg?claim=d422b6dde784d2ae312ef7daf1f31bfc)](https://aiagentslisting.com/mcp/rk-mcp)
[![Recall Kitchen on mcprush](https://mcprush.com/badge/recall-kitchen-mcp/score.svg)](https://mcprush.com/to/recall-kitchen-mcp?ref=badge)
[![Listed on MCP Collection](https://mcpcollection.com/badge/recall-kitchen.svg)](https://mcpcollection.com/server/recall-kitchen)

# rk-mcp

Go client and examples for the [Recall Kitchen](https://recallkitchen.com/?utm_source=mseep&utm_campaign=mcp-directory) MCP server (hosted, Streamable HTTP).

Recall Kitchen searches recalls and alerts from the U.S. (CPSC, FDA food, FDA MedWatch, USDA/FSIS, NHTSA, openFDA enforcement reports, U.S. Coast Guard boating, FDA drug alerts), Canada (Health Canada / CFIA), the UK (FSA, OPSS), Australia (FSANZ, ACCC), the EU (RAPEX), and Mexico (COFEPRIS, PROFECO, SENASICA).

## Hosted MCP

Public streamable HTTP: [https://app.recallkitchen.com/mcp](https://app.recallkitchen.com/mcp). Client config: [`.mcp.json`](.mcp.json). Docs: [recallkitchen.com/docs](https://recallkitchen.com/docs/).

- **Free with no key** — a few anonymous search calls per IP (5/hour, 15/day) across `search_product_recalls`, `search_recalls_by_identifier`, `search_product_recalls_by_upc`, `lookup_product`, `lookup_vin`, and `get_product_recall`. Photo (beta) search is not included.
- **Free with API key** — mint a key via MCP `signup` or [Integrations](https://app.recallkitchen.com/#/integrations). Send `X-API-Key: rk_...` (required for Grok) or `Authorization: Bearer rk_...` (Claude/Cursor). Env placeholder: `RECALL_KITCHEN_API_KEY`.
- **Anonymous x402** — after the free per-IP calls, USDC on Base at $0.025 per paid call, no signup. See [x402 pricing](#x402-pricing).
- **Account tools** (watches, inventory, notifications, API keys) need a key. `signup` and `give_feedback` need no key.
- **Rate limits** — usage is counted per account (not per key):

  | Tier | How you get it | Hourly | Daily |
  |---|---|---|---|
  | Anonymous | no key; counted per IP | 5 search calls | 15 |
  | Unverified | `signup` MCP tool, or an account whose email is not verified | 10 tool calls | 400 |
  | Verified | sign in at [app.recallkitchen.com](https://app.recallkitchen.com) with that email | 100 | 3,000 |
  | Business (paid, $49/month or $490/year) | upgrade in the app | 1,200 | 10,000 |

  MCP `initialize`, `tools/list`, `ping`, resource/prompt reads, `signup`, and `give_feedback` do not count. Rate-limited responses are HTTP 429 with `Retry-After`. `give_feedback` has its own per-IP cap (5/hour, 20/day). `lookup_vin` also allows 10 lookups per minute per client.

Local: `http://localhost:8080/mcp`. Server card: `https://app.recallkitchen.com/.well-known/mcp/server-card.json`.

Tool reference: [recallkitchen.com/docs/#mcp](https://recallkitchen.com/docs/#mcp). Implementation notes: [docs/mcp.md](https://github.com/Recall-Kitchen/recall-kitchen/blob/master/docs/mcp.md).

## Auth

Two ways to call tools:

1. **API key (recommended)** — free, higher limits. Create a key in the app under [Integrations](https://app.recallkitchen.com/#/integrations). Send `X-API-Key: rk_...` (required for Grok) or `Authorization: Bearer rk_...` (Claude Code, Cursor).
2. **x402** — anonymous USDC on Base ($0.025 per paid call, after the free per-IP calls). Set `X402_EVM_PRIVATE_KEY`. Watch, inventory, and notification tools still need an API key. The Go client refuses to sign more than 0.05 USDC per call unless you raise `MaxPaymentPerCall` / `X402_MAX_PAYMENT_PER_CALL`.

Grok's HTTP MCP client treats `Authorization: Bearer` as OAuth. Use `X-API-Key` for Grok.

```toml
# ~/.grok/config.toml
[mcp_servers.recall-kitchen]
url = "https://app.recallkitchen.com/mcp"
enabled = true

[mcp_servers.recall-kitchen.headers]
X-API-Key = "rk_..."
```

```bash
export RK_API_KEY=rk_...
```

## Tools

**Public search** (free per IP, then API key or x402; photo (beta) needs a key or x402)

| Tool | Use |
|---|---|
| `search_product_recalls` | Keyword search (websearch syntax). Optional `source`, `sources` (OR list), `since`/`until` (`YYYY-MM-DD`), `years` (rolling published window, 1–50, ignored when `since` is set), `location`, `offset`, `limit` (1–100, default 3). |
| `search_recalls_by_identifier` | Extracted identifiers: `upc`, `lot_code`, `model_number`, `product_name`, `vin` (at least one; multiple are AND-matched on the same product), plus `offset`, `limit`. Do not pass dates as `lot_code`. Prefer `lookup_vin` for a VIN-only question. |
| `search_product_recalls_by_upc` | Look up a UPC/EAN (`upc`, or `barcode` alias) or a barcode image (`image_url`, or `url` alias) and match extracted recall UPCs. `found=false` if unknown. Optional `offset`, `limit`. |
| `lookup_product` | Catalog / USDA branded-food info. Does not search recalls. |
| `lookup_vin` | Decode a 17-character VIN and list matching NHTSA campaigns for that year, make, and model. Confirm the vehicle on nhtsa.gov/recalls. Same 10 lookups/minute per client as `GET /api/vin`. Not a title, salvage, or window-sticker report. |
| `search_product_recalls_from_image` | Photo search (beta). `image_url` (or `url` alias): public HTTPS URL or `data:image/...;base64` URI, or MCP image content. No local file paths. Optional `limit`, `include_category_matches`. Requires an API key or x402; not in the free per-IP quota. |
| `get_product_recall` | One recall by `recall_id` (or `id` alias). Full description and lot codes as printed in the notice, UPCs, models, locations, contacts, image URLs. |

Search results truncate descriptions and cap extracted products at 5. Call `get_product_recall` for the full notice.

`location` is ANDed with the query. US state aliases apply (`CA` / `California`). `United States` does not match Canada/Ontario. `Canada` matches provinces; `CA` is California. `Mexico` matches Mexican states, not New Mexico. `EU` / `Europe` match European countries.

### Sources

`source` (one) or `sources` (OR list) on `search_product_recalls` accepts:

| Value | Source |
|---|---|
| `cpsc` | U.S. CPSC consumer product recalls |
| `fdafoodsafety` | FDA food recalls |
| `FDAMedWatch` | FDA medical device / MedWatch |
| `usda` | USDA / FSIS food recalls |
| `nhtsa` | NHTSA vehicle, tire, child-restraint, and equipment campaigns |
| `openfda` | FDA Recall Enterprise System enforcement reports (food, drug, device) |
| `uscg` | U.S. Coast Guard recreational boat and boating equipment campaigns |
| `fdawarns` | FDA drug alerts |
| `canada` | Health Canada / CFIA recalls and alerts |
| `ukfsa` | UK Food Standards Agency food alerts |
| `ukopss` | UK OPSS product alerts and recalls |
| `aufsanz` | Food Standards Australia New Zealand food recalls |
| `auaccc` | ACCC consumer product recalls |
| `eurapex` | EU RAPEX non-food product alerts |
| `mxcofepris` | Mexico COFEPRIS health alerts |
| `mxprofeco` | Mexico PROFECO consumer product and vehicle recalls |
| `mxsenasica` | Mexico SENASICA animal-health and agricultural product alerts |

Recall details include `sourceCountry` (ISO code) and `sourceCountryName` when the source is known.

**No key**

| Tool | Use |
|---|---|
| `signup` | Create an account and its first API key from an email. Requires `accept_terms: true`, which should be set only after the person confirms they are 13 or older and accept the Terms, Privacy Policy, and API Terms. The key is shown once. |
| `give_feedback` | Send a bug report, missing capability, bad search result, or confusing schema to the Recall Kitchen team. `message` is required. Do not send API keys, photos, or PII. Does not count against search quotas. |

**Account** (API key required)

| Tool | Use |
|---|---|
| `list_watch_patterns` | List this account's recall watch patterns. |
| `add_watch_pattern` | Add and store a recall watch pattern. Same syntax as `search_product_recalls`. |
| `remove_watch_pattern` | Permanently delete a recall watch pattern from this account. Confirm with the user before calling. |
| `list_inventory` | List this account's tracked inventory products. |
| `add_inventory_product` | Add and store a product in this account's inventory. Requires a verified account. |
| `remove_inventory_product` | Permanently delete a product from this account's inventory by id. Confirm with the user before calling. |
| `check_tracked_products` | Check this account's watch patterns and inventory against current indexed recalls. Does not create notifications. |
| `list_recall_notifications` | List recall notifications for this account. `unread` defaults to true. |
| `mark_notification_read` | Mark a recall notification as read (default) or unread, updating its stored state. |
| `list_api_keys` | List this account's API keys (id, name, prefix, created). Secrets are not shown. |
| `create_api_key` | Create and store an additional API key for this account. Unverified accounts may have one key; verified accounts may have three. |
| `revoke_api_key` | Permanently revoke an API key by `key_id` from `list_api_keys`. Confirm with the user before calling. Revoking the current key will fail subsequent calls. |

### Operations and user confirmation

- **Read-only** (`readOnlyHint: true`): `search_product_recalls`, `search_recalls_by_identifier`, `search_product_recalls_by_upc`, `lookup_product`, `lookup_vin`, `get_product_recall`, `search_product_recalls_from_image`, `check_tracked_products`, `list_watch_patterns`, `list_inventory`, `list_api_keys`, and `list_recall_notifications`. Photo (beta) search copies the image to a temporary file for the scan and deletes it afterward; it does not save a scan-history entry or keep the photo.
- **Writes** to the caller's own account: `signup` (creates an account and its first API key), `create_api_key`, `add_watch_pattern`, `add_inventory_product`, and `mark_notification_read`. `give_feedback` stores a feedback report for the Recall Kitchen team and needs no API key.
- **Destructive** (`destructiveHint: true`): `remove_watch_pattern`, `remove_inventory_product`, and `revoke_api_key`. These delete or revoke only within the caller's own account. No MCP tool deletes anything outside that account or sends messages to third parties.
- **User confirmation**: `signup` requires `accept_terms: true`, and the server rejects the call if it is missing or false. It should be set only after the person confirms they are 13 or older and accept the terms. For all other writes and the destructive removals, the server does not enforce confirmation; it relies on the MCP client to confirm with the user, guided by the tool annotations (`readOnlyHint`, `destructiveHint`). x402 payment is opt-in in the client.

See [recallkitchen.com/docs/#mcp-operations](https://recallkitchen.com/docs/#mcp-operations).


Watch patterns use the same syntax as the search box: words are AND, `OR` is or, `-term` excludes, `"quoted phrase"` is a phrase.

Prompts: `check_product`, `check_upc`, `scan_image` (photo, beta), `list_vin_campaigns` (calls `lookup_vin`; lists NHTSA campaigns by model year and make; it does not check a specific vehicle). Resources: `recall://docs/tools`, `recall://docs/sources`.

## x402 pricing

Free calls, then **$0.025 USDC** per paid call.

- **Free, no key:** `initialize`, `tools/list`, `ping`, resources, prompts, `signup`, and `give_feedback`. Each IP also gets a few anonymous search calls (5/hour, 15/day) across `search_product_recalls`, `search_recalls_by_identifier`, `search_product_recalls_by_upc`, `lookup_product`, `lookup_vin`, and `get_product_recall`.
- **Paid:** $0.025 USDC per call for those search tools after the IP quota, and for `search_product_recalls_from_image` (photo (beta)) without a key. Requests with an API key are not charged. Account tools do not work with x402.
- **Payment details:** x402 version 2, scheme `exact`, USDC on Base mainnet (`eip155:8453`). Discovery: [`/.well-known/x402`](https://app.recallkitchen.com/.well-known/x402).
- **Flow:** an empty `POST /mcp` returns HTTP 402 with a base64 `PAYMENT-REQUIRED` header (`amount` `25000` = $0.025 USDC). A paid `tools/call` without payment returns `isError: true` with the x402 payment-required object in the content and `structuredContent`. Retry the `tools/call` with the signed payload in `params._meta["x402/payment"]`. For MCP tool calls, the `PAYMENT-SIGNATURE` header does not carry the payment for a tool call; it is the HTTP payment header for the empty `POST /mcp` probe. The settlement receipt is returned in `_meta["x402/payment-response"]`.

The Go client handles this flow when `X402_EVM_PRIVATE_KEY` is set (see [Go client](#go-client)).

## Go client

```go
cc, err := rkmcp.NewClient(rkmcp.Config{
    ServerURL: "https://app.recallkitchen.com/mcp",
    APIKey:    os.Getenv("RK_API_KEY"),
})
recalls, err := cc.SearchProductRecalls(ctx, "contamination", 3)
detail, err := cc.GetProductRecall(ctx, recalls[0].ID)
hits, err := cc.SearchRecallsByIdentifier(ctx, rkmcp.IdentifierOptions{UPC: "012345678905"})
vinResult, err := cc.LookupVIN(ctx, "1HGCV1F39KA012345")
```

`APIKey` is also read from `RK_API_KEY` or `RECALL_KITCHEN_API_KEY`. The client sends `X-API-Key`. Anonymous clients can set `EVMPrivateKey` / `X402_EVM_PRIVATE_KEY` instead.

With x402, the client only pays in USDC on Base and signs at most `MaxPaymentPerCall` per tool call (a decimal USDC amount, default `"0.05"`; also read from `X402_MAX_PAYMENT_PER_CALL`). When a server lists several payment options, the client pays the first option that is USDC on Base and within that cap. A larger request fails with `rkmcp.ErrPaymentExceedsMax` and nothing is signed. Another asset or network fails with `rkmcp.ErrPaymentUnsupported`. If no listed option is payable, the call fails with a clear error and nothing is signed.

```go
cc, err := rkmcp.NewClient(rkmcp.Config{
    EVMPrivateKey:     os.Getenv("X402_EVM_PRIVATE_KEY"),
    MaxPaymentPerCall: "0.05", // USDC
})
```

Module: `github.com/Recall-Kitchen/rk-mcp/go`.

## Examples

```bash
git clone https://github.com/Recall-Kitchen/rk-mcp.git
cd rk-mcp/examples/go
export RK_API_KEY=rk_...
go run ./search_product_recalls -query "spinach" -location Iowa
go run ./get_product_recall            # searches, then fetches full text
go run ./search_by_identifier -name "infant formula"
```

See [examples/go](examples/go/).

## Other clients

- **Grok**: `X-API-Key` header (see above).
- **Claude Code**: `claude mcp add --transport http recall-kitchen https://app.recallkitchen.com/mcp --header "Authorization: Bearer ${RK_API_KEY}"`
- **Cursor**: copy [`.mcp.json`](.mcp.json) (`X-API-Key` + `RECALL_KITCHEN_API_KEY`). `Authorization: Bearer` also works.

## Support

[support@recallkitchen.com](mailto:support@recallkitchen.com)
