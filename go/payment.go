package rkmcp

import (
	"cmp"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"

	x402types "github.com/x402-foundation/x402/go/types"
)

const (
	// baseNetwork is Base mainnet (CAIP-2), the only network the client pays on.
	baseNetwork = "eip155:8453"
	// baseUSDC is the USDC contract on Base. Amounts are in its atomic units (6 decimals).
	baseUSDC     = "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"
	usdcDecimals = 6

	// DefaultMaxPaymentPerCall is the most the client signs for one tool call
	// when Config.MaxPaymentPerCall is unset: 0.05 USDC, twice Recall Kitchen's
	// $0.025 per-call price.
	DefaultMaxPaymentPerCall = "0.05"
)

var (
	// ErrPaymentExceedsMax is returned when a server asks for more than
	// Config.MaxPaymentPerCall. Nothing is signed.
	ErrPaymentExceedsMax = errors.New("x402 payment exceeds MaxPaymentPerCall")

	// ErrPaymentUnsupported is returned when a server asks for payment in an
	// asset or on a network the client does not pay with. Nothing is signed.
	ErrPaymentUnsupported = errors.New("x402 payment option not supported")
)

// parseMaxPayment converts a decimal USDC amount (e.g. "0.05") into atomic units.
func parseMaxPayment(config Config) (*big.Int, error) {
	raw := strings.TrimSpace(cmp.Or(config.MaxPaymentPerCall, os.Getenv("X402_MAX_PAYMENT_PER_CALL"), DefaultMaxPaymentPerCall))
	raw = strings.TrimPrefix(raw, "$")

	r, ok := new(big.Rat).SetString(raw)
	if !ok || r.Sign() < 0 || strings.ContainsAny(raw, "eE/") {
		return nil, fmt.Errorf("invalid MaxPaymentPerCall %q: want a decimal USDC amount like %q", raw, DefaultMaxPaymentPerCall)
	}
	r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(usdcDecimals), nil)))
	if !r.IsInt() {
		return nil, fmt.Errorf("invalid MaxPaymentPerCall %q: USDC has at most %d decimal places", raw, usdcDecimals)
	}
	return new(big.Int).Set(r.Num()), nil
}

// checkPayment refuses a payment requirement that is not USDC on Base or that
// asks for more than maxAtomic.
func checkPayment(tool string, req x402types.PaymentRequirements, maxAtomic *big.Int) error {
	if req.Network != baseNetwork || !strings.EqualFold(req.Asset, baseUSDC) {
		return fmt.Errorf("%w: %s asks for asset %s on %s; only USDC on Base (%s) is paid", ErrPaymentUnsupported, tool, req.Asset, req.Network, baseNetwork)
	}
	amount, ok := new(big.Int).SetString(strings.TrimSpace(req.Amount), 10)
	if !ok || amount.Sign() < 0 {
		return fmt.Errorf("%w: %s asks for invalid amount %q", ErrPaymentUnsupported, tool, req.Amount)
	}
	if amount.Cmp(maxAtomic) > 0 {
		return fmt.Errorf("%w: %s asks for %s USDC, max is %s USDC", ErrPaymentExceedsMax, tool, formatUSDC(amount), formatUSDC(maxAtomic))
	}
	return nil
}

// firstPayableOption returns the first payment option that is USDC on Base
// and within maxAtomic. The x402 MCP helper would otherwise sign Accepts[0]
// even when a later option is the one the client can pay. If none qualify,
// it returns a clear error and nothing should be signed.
func firstPayableOption(tool string, accepts []x402types.PaymentRequirements, maxAtomic *big.Int) (x402types.PaymentRequirements, error) {
	if len(accepts) == 0 {
		return x402types.PaymentRequirements{}, fmt.Errorf("%w: %s lists no payment options", ErrPaymentUnsupported, tool)
	}
	var errs []error
	for _, opt := range accepts {
		if err := checkPayment(tool, opt, maxAtomic); err != nil {
			errs = append(errs, err)
			continue
		}
		return opt, nil
	}
	if len(accepts) == 1 {
		return x402types.PaymentRequirements{}, errs[0]
	}
	return x402types.PaymentRequirements{}, fmt.Errorf("none of %d payment options for %s are payable within the cap on a supported network: %w", len(accepts), tool, errors.Join(errs...))
}

func formatUSDC(atomic *big.Int) string {
	s := new(big.Rat).SetFrac(atomic, new(big.Int).Exp(big.NewInt(10), big.NewInt(usdcDecimals), nil)).FloatString(usdcDecimals)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}
