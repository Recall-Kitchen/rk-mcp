[![Rk Mcp on AI Agents Listing](https://aiagentslisting.com/rk-mcp/badge.svg?claim=d422b6dde784d2ae312ef7daf1f31bfc)](https://aiagentslisting.com/mcp/rk-mcp)
[![Recall Kitchen on mcprush](https://mcprush.com/badge/recall-kitchen-mcp/score.svg)](https://mcprush.com/to/recall-kitchen-mcp?ref=badge)
[![Listed on MCP Collection](https://mcpcollection.com/badge/recall-kitchen.svg)](https://mcpcollection.com/server/recall-kitchen)

# rk-mcp

[![Indexed on TensorBlock MCP Index](https://mcp-index.tensorblock.co/v1/servers/github-recall-kitchen-rk-mcp-745f3940/badge.svg)](https://www.tensorblock.co/mcp/servers/github-recall-kitchen-rk-mcp-745f3940)

Go client and examples for the [Recall Kitchen](https://recallkitchen.com/?utm_source=mseep&utm_campaign=mcp-directory) MCP server (hosted, Streamable HTTP).

Recall Kitchen searches U.S. CPSC, FDA food, FDA MedWatch, USDA, and NHTSA vehicle recalls.

## Hosted MCP

Public streamable HTTP: [https://app.recallkitchen.com/mcp](https://app.recallkitchen.com/mcp). Client config: [`.mcp.json`](.mcp.json). Docs: [recallkitchen.com/docs](https://recallkitchen.com/docs/).

- **Free with API key** — mint a key via MCP `signup` or [Integrations](https://app.recallkitchen.com/#/integrations). Send `X-API-Key: rk_...` (required for Grok) or `Authorization: Bearer rk_...` (Claude/Cursor). Env placeholder: `RECALL_KITCHEN_API_KEY`.
- **Anonymous x402** — USDC on Base at $0.025/call, no signup.
- **Account tools** (watches, inventory, notifications, API keys) need a key. `signup` and `give_feedback` need no key.
- **Rate limits** — about 60 tool calls/hour unverified vs about 600/hour after verified sign-in at [app.recallkitchen.com](https://app.recallkitchen.com).

Local: `http://localhost:8080/mcp`. Server card: `https://app.recallkitchen.com/.well-known/mcp/server-card.json`.

Tool reference: [recallkitchen.com/docs/#mcp](https://recallkitchen.com/docs/#mcp). Implementation notes: [docs/mcp.md](https://github.com/Recall-Kitchen/recall-kitchen/blob/master/docs/mcp.md).

## Auth

Two ways to call tools:

1. **API key (recommended)** — free, higher limits. Create a key in the app under [Integrations](https://app.recallkitchen.com/#/integrations). Send `X-API-Key: rk_...` (required for Grok) or `Authorization: Bearer rk_...` (Claude Code, Cursor).
2. **x402** — anonymous USDC on Base (~$0.025 / call). Set `X402_EVM_PRIVATE_KEY`. Watch, inventory, and notification tools still need an API key. The Go client refuses to sign more than 0.05 USDC per call unless you raise `MaxPaymentPerCall` / `X402_MAX_PAYMENT_PER_CALL`.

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

**Public** (API key or x402)

| Tool | Use |
|---|---|
| `search_product_recalls` | Keyword search. Optional `source`, `since`/`until` (`YYYY-MM-DD`), `location`, `offset`, `limit` (1–100, default 3). |
| `search_recalls_by_identifier` | Exact UPC, product name, or vehicle make and model. |
| `search_product_recalls_by_upc` | Look up a UPC and match extracted recall UPCs. `found=false` if unknown. |
| `lookup_product` | Catalog / USDA branded-food info. Does not search recalls. |
| `lookup_vin` | Decode a 17-character VIN and list matching NHTSA campaigns for that year, make, and model. Confirm the vehicle on nhtsa.gov/recalls. Same 10 lookups/minute per client as `GET /api/vin`. Not a title, salvage, or window-sticker report. |
| `search_product_recalls_from_image` | Photo search (beta). Public HTTPS URL, `data:image/...;base64` URI, or MCP image content. No local file paths. |
| `get_product_recall` | Full description and lot codes as printed in the notice, UPCs, models, locations, contacts, image URLs. |

Search results truncate descriptions and cap extracted products at 5. Call `get_product_recall` for the full notice.

`location` is ANDed with the query. `CA` matches California / "northern california". `United States` matches U.S. notices, not Canada/Ontario.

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
