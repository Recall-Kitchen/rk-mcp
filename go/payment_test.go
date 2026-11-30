package rkmcp

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	x402types "github.com/x402-foundation/x402/go/types"
)

// testEVMKey is the well-known first Hardhat/Anvil development key. It holds no funds.
const testEVMKey = "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

func TestParseMaxPayment(t *testing.T) {
	t.Setenv("X402_MAX_PAYMENT_PER_CALL", "")

	cases := map[string]int64{
		"":       50_000, // default 0.05 USDC
		"0.025":  25_000,
		"$0.10":  100_000,
		"1":      1_000_000,
		"0":      0,
		"0.0001": 100,
	}
	for in, want := range cases {
		got, err := parseMaxPayment(Config{MaxPaymentPerCall: in})
		require.NoError(t, err, in)
		require.Equal(t, big.NewInt(want), got, in)
	}

	for _, in := range []string{"abc", "-1", "0.0000001", "1e3", "1/2"} {
		_, err := parseMaxPayment(Config{MaxPaymentPerCall: in})
		require.Error(t, err, in)
	}

	t.Setenv("X402_MAX_PAYMENT_PER_CALL", "0.5")
	got, err := parseMaxPayment(Config{})
	require.NoError(t, err)
	require.Equal(t, big.NewInt(500_000), got)
}

func TestCheckPayment(t *testing.T) {
	maxAtomic := big.NewInt(50_000)
	req := func(amount string) x402types.PaymentRequirements {
		return x402types.PaymentRequirements{Scheme: "exact", Network: baseNetwork, Asset: baseUSDC, Amount: amount}
	}

	require.NoError(t, checkPayment("t", req("25000"), maxAtomic))
	require.NoError(t, checkPayment("t", req("50000"), maxAtomic))

	err := checkPayment("t", req("50001"), maxAtomic)
	require.ErrorIs(t, err, ErrPaymentExceedsMax)

	err = checkPayment("t", req("1000000000"), maxAtomic) // 1,000 USDC
	require.ErrorIs(t, err, ErrPaymentExceedsMax)
	require.Contains(t, err.Error(), "1000 USDC")
	require.Contains(t, err.Error(), "0.05 USDC")

	for _, amount := range []string{"", "abc", "-1", "0.5"} {
		require.ErrorIs(t, checkPayment("t", req(amount), maxAtomic), ErrPaymentUnsupported, amount)
	}

	other := req("1")
	other.Asset = "0x0000000000000000000000000000000000000001"
	require.ErrorIs(t, checkPayment("t", other, maxAtomic), ErrPaymentUnsupported)

	other = req("1")
	other.Network = "eip155:1"
	require.ErrorIs(t, checkPayment("t", other, maxAtomic), ErrPaymentUnsupported)
}

func TestFirstPayableOption(t *testing.T) {
	maxAtomic := big.NewInt(50_000)
	base := func(amount string) x402types.PaymentRequirements {
		return x402types.PaymentRequirements{Scheme: "exact", Network: baseNetwork, Asset: baseUSDC, Amount: amount}
	}
	eth := func(amount string) x402types.PaymentRequirements {
		opt := base(amount)
		opt.Network = "eip155:1"
		return opt
	}
	otherAsset := func(amount string) x402types.PaymentRequirements {
		opt := base(amount)
		opt.Asset = "0x0000000000000000000000000000000000000001"
		return opt
	}

	got, err := firstPayableOption("t", []x402types.PaymentRequirements{base("25000")}, maxAtomic)
	require.NoError(t, err)
	require.Equal(t, "25000", got.Amount)

	// Skip an over-cap first option and an unsupported network, pay the later Base USDC price.
	got, err = firstPayableOption("t", []x402types.PaymentRequirements{
		base("1000000000"), // 1,000 USDC
		eth("25000"),
		base("25000"),
	}, maxAtomic)
	require.NoError(t, err)
	require.Equal(t, "25000", got.Amount)
	require.Equal(t, baseNetwork, got.Network)

	got, err = firstPayableOption("t", []x402types.PaymentRequirements{otherAsset("1"), base("50000")}, maxAtomic)
	require.NoError(t, err)
	require.Equal(t, "50000", got.Amount)

	_, err = firstPayableOption("t", nil, maxAtomic)
	require.ErrorIs(t, err, ErrPaymentUnsupported)
	require.Contains(t, err.Error(), "no payment options")

	_, err = firstPayableOption("t", []x402types.PaymentRequirements{base("50001")}, maxAtomic)
	require.ErrorIs(t, err, ErrPaymentExceedsMax)

	_, err = firstPayableOption("t", []x402types.PaymentRequirements{base("1000000000"), base("2000000000")}, maxAtomic)
	require.ErrorIs(t, err, ErrPaymentExceedsMax)
	require.Contains(t, err.Error(), "none of 2 payment options")

	_, err = firstPayableOption("t", []x402types.PaymentRequirements{eth("25000"), otherAsset("25000")}, maxAtomic)
	require.ErrorIs(t, err, ErrPaymentUnsupported)
	require.Contains(t, err.Error(), "none of 2 payment options")

	_, err = firstPayableOption("t", []x402types.PaymentRequirements{eth("25000"), base("1000000000")}, maxAtomic)
	require.ErrorIs(t, err, ErrPaymentUnsupported)
	require.ErrorIs(t, err, ErrPaymentExceedsMax)
	require.Contains(t, err.Error(), "none of 2 payment options")
}

// paymentOption is one x402 offer used by paywallServer.
func paymentOption(network, asset, amount string) x402types.PaymentRequirements {
	return x402types.PaymentRequirements{
		Scheme:            "exact",
		Network:           network,
		Asset:             asset,
		Amount:            amount,
		PayTo:             "0x000000000000000000000000000000000000dEaD",
		MaxTimeoutSeconds: 60,
		Extra:             map[string]any{"name": "USD Coin", "version": "2"},
	}
}

func basePaymentOption(amount string) x402types.PaymentRequirements {
	return paymentOption(baseNetwork, baseUSDC, amount)
}

// paidPayment is the option a test client signed and sent back to the paywall.
type paidPayment struct {
	Amount  string
	Network string
	Asset   string
}

func paymentFromMeta(raw any) (paidPayment, bool) {
	body, err := json.Marshal(raw)
	if err != nil {
		return paidPayment{}, false
	}
	var payload x402types.PaymentPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return paidPayment{}, false
	}
	return paidPayment{
		Amount:  payload.Accepted.Amount,
		Network: payload.Accepted.Network,
		Asset:   payload.Accepted.Asset,
	}, payload.Accepted.Amount != ""
}

// paywallServer starts a local MCP server whose get_product_recall tool asks
// for an x402 payment and records the signed option. A single amount is a
// USDC-on-Base offer in atomic units; use paywallServerOptions for several offers.
func paywallServer(t *testing.T, amount string) (url string, paid *atomic.Int32) {
	t.Helper()
	url, paid, _ = paywallServerOptions(t, basePaymentOption(amount))
	return url, paid
}

func paywallServerOptions(t *testing.T, accepts ...x402types.PaymentRequirements) (url string, paid *atomic.Int32, last *atomic.Value) {
	t.Helper()
	paid = new(atomic.Int32)
	last = new(atomic.Value)

	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test", Version: "test"}, nil)
	server.AddTool(&mcpsdk.Tool{
		Name:        "get_product_recall",
		InputSchema: json.RawMessage(`{"type":"object"}`),
	}, func(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
		if raw, ok := req.Params.Meta["x402/payment"]; ok {
			paid.Add(1)
			if got, ok := paymentFromMeta(raw); ok {
				last.Store(got)
			}
			return &mcpsdk.CallToolResult{
				Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: `{"id":"r1","title":"paid"}`}},
			}, nil
		}
		pr := x402types.PaymentRequired{
			X402Version: 2,
			Error:       "payment required",
			Resource:    &x402types.ResourceInfo{URL: "mcp://tool/get_product_recall"},
			Accepts:     accepts,
		}
		body, err := json.Marshal(pr)
		if err != nil {
			return nil, err
		}
		var structured map[string]any
		if err := json.Unmarshal(body, &structured); err != nil {
			return nil, err
		}
		return &mcpsdk.CallToolResult{
			IsError:           true,
			StructuredContent: structured,
			Content:           []mcpsdk.Content{&mcpsdk.TextContent{Text: string(body)}},
		}, nil
	})

	ts := httptest.NewServer(mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server { return server }, nil))
	t.Cleanup(ts.Close)
	return ts.URL, paid, last
}

func TestClient_X402MaxPayment(t *testing.T) {
	t.Setenv("RK_API_KEY", "")
	t.Setenv("RECALL_KITCHEN_API_KEY", "")
	t.Setenv("X402_MAX_PAYMENT_PER_CALL", "")

	t.Run("over cap is refused", func(t *testing.T) {
		url, paid := paywallServer(t, "1000000000") // 1,000 USDC
		cc, err := NewClient(Config{ServerURL: url, Timeout: 5 * time.Second, EVMPrivateKey: testEVMKey})
		require.NoError(t, err)
		t.Cleanup(func() { _ = cc.Close() })

		_, err = cc.GetProductRecall(context.Background(), "r1")
		require.Error(t, err)
		require.True(t, errors.Is(err, ErrPaymentExceedsMax), err.Error())
		require.Zero(t, paid.Load())
	})

	t.Run("at price is paid", func(t *testing.T) {
		url, paid := paywallServer(t, "25000") // 0.025 USDC
		cc, err := NewClient(Config{ServerURL: url, Timeout: 5 * time.Second, EVMPrivateKey: testEVMKey})
		require.NoError(t, err)
		t.Cleanup(func() { _ = cc.Close() })

		got, err := cc.GetProductRecall(context.Background(), "r1")
		require.NoError(t, err)
		require.Equal(t, "r1", got.ID)
		require.EqualValues(t, 1, paid.Load())
	})

	t.Run("custom cap", func(t *testing.T) {
		url, paid := paywallServer(t, "25000")
		cc, err := NewClient(Config{ServerURL: url, Timeout: 5 * time.Second, EVMPrivateKey: testEVMKey, MaxPaymentPerCall: "0.01"})
		require.NoError(t, err)
		t.Cleanup(func() { _ = cc.Close() })

		_, err = cc.GetProductRecall(context.Background(), "r1")
		require.ErrorIs(t, err, ErrPaymentExceedsMax)
		require.Zero(t, paid.Load())
	})

	t.Run("invalid cap", func(t *testing.T) {
		url, _ := paywallServer(t, "25000")
		_, err := NewClient(Config{ServerURL: url, Timeout: 5 * time.Second, EVMPrivateKey: testEVMKey, MaxPaymentPerCall: "lots"})
		require.ErrorContains(t, err, "invalid MaxPaymentPerCall")
	})
}

func TestClient_X402SelectsPayableOption(t *testing.T) {
	t.Setenv("RK_API_KEY", "")
	t.Setenv("RECALL_KITCHEN_API_KEY", "")
	t.Setenv("X402_MAX_PAYMENT_PER_CALL", "")

	newClient := func(t *testing.T, url string) Client {
		t.Helper()
		cc, err := NewClient(Config{ServerURL: url, Timeout: 5 * time.Second, EVMPrivateKey: testEVMKey})
		require.NoError(t, err)
		t.Cleanup(func() { _ = cc.Close() })
		return cc
	}

	t.Run("skips over-cap first offer", func(t *testing.T) {
		url, paid, last := paywallServerOptions(t,
			basePaymentOption("1000000000"), // 1,000 USDC, the option a naive client would sign
			basePaymentOption("25000"),
		)
		cc := newClient(t, url)

		got, err := cc.GetProductRecall(context.Background(), "r1")
		require.NoError(t, err)
		require.Equal(t, "r1", got.ID)
		require.EqualValues(t, 1, paid.Load())
		selected, ok := last.Load().(paidPayment)
		require.True(t, ok)
		require.Equal(t, "25000", selected.Amount)
		require.Equal(t, baseNetwork, selected.Network)
		require.Equal(t, baseUSDC, selected.Asset)
	})

	t.Run("skips unsupported network then pays Base", func(t *testing.T) {
		url, paid, last := paywallServerOptions(t,
			paymentOption("eip155:1", baseUSDC, "25000"),
			basePaymentOption("25000"),
		)
		cc := newClient(t, url)

		got, err := cc.GetProductRecall(context.Background(), "r1")
		require.NoError(t, err)
		require.Equal(t, "r1", got.ID)
		require.EqualValues(t, 1, paid.Load())
		selected, ok := last.Load().(paidPayment)
		require.True(t, ok)
		require.Equal(t, "25000", selected.Amount)
		require.Equal(t, baseNetwork, selected.Network)
	})

	t.Run("no payable option", func(t *testing.T) {
		url, paid, _ := paywallServerOptions(t,
			paymentOption("eip155:1", baseUSDC, "25000"),
			basePaymentOption("1000000000"),
		)
		cc := newClient(t, url)

		_, err := cc.GetProductRecall(context.Background(), "r1")
		require.Error(t, err)
		require.ErrorIs(t, err, ErrPaymentUnsupported)
		require.ErrorIs(t, err, ErrPaymentExceedsMax)
		require.Contains(t, err.Error(), "none of 2 payment options")
		require.Zero(t, paid.Load())
	})

	t.Run("empty accepts", func(t *testing.T) {
		url, paid, _ := paywallServerOptions(t)
		cc := newClient(t, url)

		_, err := cc.GetProductRecall(context.Background(), "r1")
		// The x402 helper does not invoke payment hooks when Accepts is empty,
		// so the 402 body is returned as a tool error and nothing is signed.
		require.Error(t, err)
		require.Zero(t, paid.Load())
	})
}
