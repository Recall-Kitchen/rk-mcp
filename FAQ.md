# FAQ

## Do I have to pay?

No. Without a key, each IP gets a few free search calls (5/hour, 15/day). After that, anonymous calls pay with x402 ($0.025 USDC per paid call, USDC on Base). Or create a free API key with the `signup` tool or under [Integrations](https://app.recallkitchen.com/#/integrations) and send `X-API-Key` or `Authorization: Bearer`.

## What are the rate limits?

Counted per account (not per key): unverified signup keys get 10 tool calls/hour and 400/day; verified accounts (sign in at [app.recallkitchen.com](https://app.recallkitchen.com) with the signup email) get 100/hour and 3,000/day; Business is 1,200/hour and 10,000/day. Anonymous callers without a key get 5 search calls/hour and 15/day per IP, then x402. `initialize`, `tools/list`, `ping`, resources, prompts, `signup`, and `give_feedback` do not count.

## Why does Grok fail with "Auth required, when send initialize request"?

Grok treats `Authorization: Bearer` as MCP OAuth. Recall Kitchen does not implement OAuth. Use `X-API-Key` instead.

## Why is the description truncated?

Search tools return compact results so agents stay inside context. Call `get_product_recall` with the `id` for the full text and full extracted lists.

## Can I pass a local image path?

No. `search_product_recalls_from_image` accepts a public HTTPS URL, a `data:image/...;base64` URI, or MCP image content. Local and loopback URLs are rejected.

## Why didn't my watch pattern fire?

Patterns use search-box syntax, not substring `Contains`. `Generac Generator -Portable` means Generac AND Generator AND NOT Portable. Set a severity at or above your notification minimum. Location of interest filters state-only notices.

## Vehicle / VIN search?

Yes. Call `lookup_vin` with a 17-character VIN (preferred), or pass `vin` to `search_recalls_by_identifier`. It decodes the vehicle and lists matching NHTSA campaigns for that year, make, and model; confirm the vehicle on nhtsa.gov/recalls. It is not a title, salvage, or window-sticker report. `lookup_vin` also allows 10 lookups per minute per client.

## Which sources are covered?

U.S.: `cpsc`, `fdafoodsafety`, `FDAMedWatch`, `usda`, `nhtsa`, `openfda`, `uscg`, `fdawarns`. Canada: `canada`. UK: `ukfsa`, `ukopss`. Australia: `aufsanz`, `auaccc`. EU: `eurapex`. Mexico: `mxcofepris`, `mxprofeco`, `mxsenasica`. Filter `search_product_recalls` with `source` or `sources` (OR list). See the `recall://docs/sources` resource.

## More help

[recallkitchen.com/docs](https://recallkitchen.com/docs/) · [docs/mcp.md](https://github.com/Recall-Kitchen/recall-kitchen/blob/master/docs/mcp.md) · [support@recallkitchen.com](mailto:support@recallkitchen.com)
