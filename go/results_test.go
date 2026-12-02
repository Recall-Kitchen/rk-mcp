package rkmcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

// fixedResultServer starts a local MCP server whose tools all return body as
// a non-error text result.
func fixedResultServer(t *testing.T, body string) string {
	t.Helper()
	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test", Version: "test"}, nil)
	handler := func(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
		return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: body}}}, nil
	}
	for _, name := range []string{"search_product_recalls", "get_product_recall", "search_recalls_by_identifier", "lookup_vin"} {
		server.AddTool(&mcpsdk.Tool{Name: name, InputSchema: json.RawMessage(`{"type":"object"}`)}, handler)
	}
	ts := httptest.NewServer(mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server { return server }, nil))
	t.Cleanup(ts.Close)
	return ts.URL
}

func fixedResultClient(t *testing.T, body string) Client {
	t.Helper()
	cc, err := NewClient(Config{ServerURL: fixedResultServer(t, body), Timeout: 5 * time.Second, APIKey: "rk_test"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = cc.Close() })
	return cc
}

const paymentRequiredBody = `{"x402Version":2,"error":"payment required","accepts":[{"scheme":"exact","network":"eip155:8453","asset":"0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913","amount":"25000","payTo":"0x000000000000000000000000000000000000dEaD","maxTimeoutSeconds":60}]}`

func TestCallTool_RejectsBadBodies(t *testing.T) {
	bad := map[string]string{
		"empty object":     `{}`,
		"payment required": paymentRequiredBody,
		"error string":     `{"error":"rate limited"}`,
		"error object":     `{"error":{"code":-32000,"message":"boom"}}`,
		"null":             `null`,
		"array":            `[]`,
		"not json":         `rate limited`,
	}
	for name, body := range bad {
		t.Run(name, func(t *testing.T) {
			cc := fixedResultClient(t, body)
			ctx := context.Background()

			recalls, err := cc.SearchProductRecalls(ctx, "x", 1)
			require.ErrorIs(t, err, ErrInvalidResponse)
			require.Nil(t, recalls)

			res, err := cc.SearchRecallsByIdentifier(ctx, IdentifierOptions{UPC: "1"})
			require.ErrorIs(t, err, ErrInvalidResponse)
			require.Nil(t, res)

			recall, err := cc.GetProductRecall(ctx, "r1")
			require.ErrorIs(t, err, ErrInvalidResponse)
			require.Nil(t, recall)

			vin, err := cc.LookupVIN(ctx, "1HGCV1F39KA012345")
			require.ErrorIs(t, err, ErrInvalidResponse)
			require.Nil(t, vin)
		})
	}
}

func TestCallTool_AcceptsValidBodies(t *testing.T) {
	ctx := context.Background()

	cc := fixedResultClient(t, `{"recalls":[{"id":"r1","title":"t"}],"offset":0}`)
	recalls, err := cc.SearchProductRecalls(ctx, "x", 1)
	require.NoError(t, err)
	require.Len(t, recalls, 1)

	// An empty search is a valid result.
	for _, body := range []string{`{"recalls":[],"offset":0}`, `{"recalls":null,"offset":0}`} {
		cc = fixedResultClient(t, body)
		res, err := cc.SearchRecallsByIdentifier(ctx, IdentifierOptions{UPC: "1"})
		require.NoError(t, err, body)
		require.Empty(t, res.Recalls)
	}

	cc = fixedResultClient(t, `{"id":"r1","title":"t","description":"d"}`)
	recall, err := cc.GetProductRecall(ctx, "r1")
	require.NoError(t, err)
	require.Equal(t, "r1", recall.ID)

	cc = fixedResultClient(t, `{"decoder":"vpic","vehicle":{"make":"HONDA","modelYear":2019},"recalls":[],"openRecallCheckUrl":"https://www.nhtsa.gov/recalls","note":"nhtsa.gov/recalls"}`)
	vin, err := cc.LookupVIN(ctx, "1HGCV1F39KA012345")
	require.NoError(t, err)
	require.Equal(t, "vpic", vin.Decoder)
	require.Equal(t, "HONDA", vin.Vehicle.Make)
	require.Equal(t, 2019, vin.Vehicle.ModelYear)
	require.Equal(t, "https://www.nhtsa.gov/recalls", vin.OpenRecallCheckURL)
}

func TestLookupVIN_RequiresVIN(t *testing.T) {
	cc := fixedResultClient(t, `{"openRecallCheckUrl":"https://www.nhtsa.gov/recalls"}`)
	_, err := cc.LookupVIN(context.Background(), "  ")
	require.EqualError(t, err, "vin is required")
}

func TestGetProductRecall_RequiresID(t *testing.T) {
	cc := fixedResultClient(t, `{"id":"","title":"t"}`)
	_, err := cc.GetProductRecall(context.Background(), "r1")
	require.ErrorIs(t, err, ErrInvalidResponse)
}
