# search_product_recalls

Calls `search_product_recalls`. Descriptions are truncated; use [get_product_recall](../get_product_recall/) for the full text.

```bash
export RK_API_KEY=rk_...
go run . -query spinach -location Iowa -limit 3
```

Flags: `-address`, `-query`, `-source` (`cpsc`, `fdafoodsafety`, `FDAMedWatch`, `usda`, `nhtsa`, `canada`, `openfda`, `ukfsa`, `ukopss`, `aufsanz`, `auaccc`, `uscg`, `eurapex`, `mxcofepris`, `mxprofeco`, `mxsenasica`, `fdawarns`), `-location`, `-limit`.

Auth: `RK_API_KEY` / `RECALL_KITCHEN_API_KEY`, or `X402_EVM_PRIVATE_KEY` for anonymous x402 (free per-IP calls first, then $0.025 USDC per paid call on Base). Without either, the program prints setup help and exits 0 (so CI can compile-run it).
