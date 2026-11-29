package calc

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"
)

// ===== Error Definitions =====

var (
	ErrOverflow       = errors.New("integer overflow")
	ErrUnderflow      = errors.New("integer underflow")
	ErrDivisionByZero = errors.New("division by zero")
	ErrInvalidInput   = errors.New("invalid input")
)

// ===== Validation Functions =====

// MaxSlippageBasisPoints is the maximum allowed slippage (99.99% = 9999 bps)
// This prevents the wrap amount from doubling when slippage is 100%
const MaxSlippageBasisPoints uint64 = 9999

// validateAmount checks if amount is valid
func validateAmount(amount uint64, name string) error {
	if amount < 0 {
		return ErrInvalidInput
	}
	return nil
}

// validateBasisPoints checks if basis points are within valid range (0-10000)
func validateBasisPoints(basisPoints uint64) error {
	if basisPoints > 10000 {
		return ErrInvalidInput
	}
	return nil
}

// checkMulOverflow checks if multiplication would overflow
func checkMulOverflow(a, b uint64) error {
	if a == 0 || b == 0 {
		return nil
	}
	hi, _ := bits.Mul64(a, b)
	if hi != 0 {
		return ErrOverflow
	}
	return nil
}

// checkAddOverflow checks if addition would overflow
func checkAddOverflow(a, b uint64) error {
	if a > math.MaxUint64-b {
		return ErrOverflow
	}
	return nil
}

// ===== Common Calculation Functions =====

// ComputeFee calculates transaction fee based on amount and fee basis points
// Includes overflow protection
func ComputeFee(amount uint64, feeBasisPoints uint64) (uint64, error) {
	product := new(big.Int).Mul(new(big.Int).SetUint64(amount), new(big.Int).SetUint64(feeBasisPoints))
	product.Add(product, big.NewInt(9999)).Div(product, big.NewInt(10000))
	if !product.IsUint64() {
		return 0, ErrOverflow
	}
	return product.Uint64(), nil
}

// CeilDiv uses quotient and remainder, avoiding addition overflow.
func CeilDiv(a, b uint64) (uint64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	result := a / b
	if a%b != 0 {
		result++
	}
	return result, nil
}

// CalculateWithSlippageBuy matches Rust's clamped, saturating u64 budget.
func CalculateWithSlippageBuy(amount uint64, basisPoints uint64) (uint64, error) {
	bps := ClampSlippageBasisPoints(basisPoints)
	result := new(big.Int).Mul(new(big.Int).SetUint64(amount), new(big.Int).SetUint64(bps))
	result.Div(result, big.NewInt(10000)).Add(result, new(big.Int).SetUint64(amount))
	if !result.IsUint64() {
		return math.MaxUint64, nil
	}
	return result.Uint64(), nil
}

// CalculateWithSlippageSell matches Rust: zero remains zero, slippage is clamped.
func CalculateWithSlippageSell(amount uint64, basisPoints uint64) (uint64, error) {
	product := new(big.Int).Mul(new(big.Int).SetUint64(amount), new(big.Int).SetUint64(ClampSlippageBasisPoints(basisPoints)))
	product.Div(product, big.NewInt(10000))
	return amount - product.Uint64(), nil
}

// ===== PumpFun Calculations =====

// PumpFun Constants from Rust: src/instruction/utils/pumpfun.rs global_constants
const (
	PumpFunFeeBasisPoints      uint64 = 95 // Protocol fee (NOT 100!)
	PumpFunCreatorFee          uint64 = 30 // Creator fee (NOT 50!)
	PumpFunInitialVirtualToken        = 1073000000000000
	PumpFunInitialVirtualSol          = 30000000000
	PumpFunInitialRealToken           = 793100000000000 // Fixed: was 793000000000000
	PumpFunTokenTotalSupply           = 1000000000000000
)

// GetBuyTokenAmountFromSolAmount calculates tokens received for SOL input on PumpFun
func GetBuyTokenAmountFromSolAmount(
	virtualTokenReserves uint64,
	virtualSolReserves uint64,
	realTokenReserves uint64,
	hasCreator bool,
	amount uint64,
	block0FeeBps ...uint64,
) uint64 {
	result, _ := GetBuyTokenAmountFromSolAmountU128(new(big.Int).SetUint64(virtualTokenReserves), new(big.Int).SetUint64(virtualSolReserves), new(big.Int).SetUint64(realTokenReserves), hasCreator, amount, block0FeeBps...)
	return result
}

// GetSellSolAmountFromTokenAmount calculates SOL received for token input on PumpFun
func GetSellSolAmountFromTokenAmount(
	virtualTokenReserves uint64,
	virtualSolReserves uint64,
	hasCreator bool,
	amount uint64,
	block0FeeBps ...uint64,
) uint64 {
	result, _ := GetSellSolAmountFromTokenAmountU128(new(big.Int).SetUint64(virtualTokenReserves), new(big.Int).SetUint64(virtualSolReserves), hasCreator, amount, block0FeeBps...)
	return result
}

// ===== PumpSwap Calculations =====

// PumpSwap Constants from Rust: src/instruction/utils/pumpswap.rs accounts
const (
	PumpSwapLPFeeBasisPoints          uint64 = 25 // 0.25% (was 20)
	PumpSwapProtocolFeeBasisPoints    uint64 = 5  // 0.05% (was 20)
	PumpSwapCoinCreatorFeeBasisPoints uint64 = 5  // 0.05% (was 10)
)

var (
	pumpSwapI128Min = new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 127))
	pumpSwapI128Max = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))
)

type PumpSwapFeeBasisPoints struct {
	LPFeeBasisPoints          uint64
	ProtocolFeeBasisPoints    uint64
	CoinCreatorFeeBasisPoints uint64
}

func LegacyPumpSwapFeeBasisPoints(hasCoinCreator bool) PumpSwapFeeBasisPoints {
	coinCreatorFee := uint64(0)
	if hasCoinCreator {
		coinCreatorFee = PumpSwapCoinCreatorFeeBasisPoints
	}
	return PumpSwapFeeBasisPoints{
		LPFeeBasisPoints:          PumpSwapLPFeeBasisPoints,
		ProtocolFeeBasisPoints:    PumpSwapProtocolFeeBasisPoints,
		CoinCreatorFeeBasisPoints: coinCreatorFee,
	}
}

// BuyBaseInputResult contains results for buying base tokens with base amount input
type BuyBaseInputResult struct {
	InternalQuoteAmount uint64
	UIQuote             uint64
	MaxQuote            uint64
}

// BuyQuoteInputResult contains results for buying base tokens with quote amount input
type BuyQuoteInputResult struct {
	Base                     uint64
	InternalQuoteWithoutFees uint64
	MaxQuote                 uint64
}

// SellBaseInputResult contains results for selling base tokens with base amount input
type SellBaseInputResult struct {
	UIQuote                uint64
	MinQuote               uint64
	InternalQuoteAmountOut uint64
}

// SellQuoteInputResult contains results for selling base tokens with quote amount input
type SellQuoteInputResult struct {
	InternalRawQuote uint64
	Base             uint64
	MinQuote         uint64
}

// EffectiveQuoteReserves returns the PumpSwap reserves used for pricing.
// virtualQuoteReserves is a signed i128 on chain; nil is treated as zero.
// Zero is a valid reserve snapshot; trade quotes reject depleted effective reserves.
func EffectiveQuoteReserves(quoteVaultBalance uint64, virtualQuoteReserves *big.Int) (uint64, error) {
	effective := new(big.Int).SetUint64(quoteVaultBalance)
	if virtualQuoteReserves != nil {
		if virtualQuoteReserves.Cmp(pumpSwapI128Min) < 0 || virtualQuoteReserves.Cmp(pumpSwapI128Max) > 0 {
			return 0, fmt.Errorf("virtual quote reserves are outside the signed i128 range: %s", virtualQuoteReserves)
		}
		effective.Add(effective, virtualQuoteReserves)
	}
	if effective.Sign() < 0 || !effective.IsUint64() {
		virtual := "0"
		if virtualQuoteReserves != nil {
			virtual = virtualQuoteReserves.String()
		}
		return 0, fmt.Errorf("invalid effective quote reserves: raw=%d, virtual=%s", quoteVaultBalance, virtual)
	}
	return effective.Uint64(), nil
}

// BuyBaseInputInternal calculates quote needed to buy base tokens on PumpSwap
func BuyBaseInputInternal(
	base uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	hasCoinCreator bool,
) (*BuyBaseInputResult, error) {
	fees := LegacyPumpSwapFeeBasisPoints(hasCoinCreator)
	return BuyBaseInputInternalWithFees(base, slippageBasisPoints, baseReserve, quoteReserve, virtualQuoteReserves, fees)
}

func BuyBaseInputInternalWithFees(
	base uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	feeBasisPoints PumpSwapFeeBasisPoints,
) (*BuyBaseInputResult, error) {
	effective, err := pumpSwapReserves(baseReserve, quoteReserve, virtualQuoteReserves)
	if err != nil {
		return nil, err
	}
	if base >= baseReserve {
		return nil, ErrPoolDepleted
	}
	raw, err := pumpSwapDiv(new(big.Int).Mul(pumpSwapInt(effective), pumpSwapInt(base)), pumpSwapInt(baseReserve-base), true)
	if err != nil {
		return nil, err
	}
	fees, _, err := pumpSwapFees(raw, feeBasisPoints)
	if err != nil {
		return nil, err
	}
	if err := checkAddOverflow(raw, fees); err != nil {
		return nil, err
	}
	total := raw + fees
	maxQuote, err := CalculateWithSlippageBuy(total, slippageBasisPoints)
	if err != nil {
		return nil, err
	}
	return &BuyBaseInputResult{InternalQuoteAmount: raw, UIQuote: total, MaxQuote: maxQuote}, nil
}

// BuyQuoteInputInternal calculates base tokens received for quote input on PumpSwap
func BuyQuoteInputInternal(
	quote uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	hasCoinCreator bool,
) (*BuyQuoteInputResult, error) {
	fees := LegacyPumpSwapFeeBasisPoints(hasCoinCreator)
	return BuyQuoteInputInternalWithFees(quote, slippageBasisPoints, baseReserve, quoteReserve, virtualQuoteReserves, fees)
}

func BuyQuoteInputInternalWithFees(
	quote uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	feeBasisPoints PumpSwapFeeBasisPoints,
) (*BuyQuoteInputResult, error) {
	effective, err := pumpSwapReserves(baseReserve, quoteReserve, virtualQuoteReserves)
	if err != nil {
		return nil, err
	}
	sum, err := pumpSwapFeeSum(feeBasisPoints)
	if err != nil {
		return nil, err
	}
	if err := checkAddOverflow(sum, 10000); err != nil {
		return nil, err
	}
	net, err := pumpSwapDiv(new(big.Int).Mul(pumpSwapInt(quote), big.NewInt(10000)), pumpSwapInt(sum+10000), false)
	if err != nil {
		return nil, err
	}
	fees, _, err := pumpSwapFees(net, feeBasisPoints)
	if err != nil {
		return nil, err
	}
	total := new(big.Int).Add(pumpSwapInt(net), pumpSwapInt(fees))
	if total.Cmp(pumpSwapInt(quote)) > 0 {
		over := new(big.Int).Sub(total, pumpSwapInt(quote))
		if over.Cmp(pumpSwapInt(net)) > 0 {
			return nil, ErrFeesExceedOutput
		}
		net -= over.Uint64()
	}
	if net == 0 {
		return nil, ErrInvalidInput
	}
	input := net - 1
	output, err := pumpSwapDiv(new(big.Int).Mul(pumpSwapInt(baseReserve), pumpSwapInt(input)), new(big.Int).Add(pumpSwapInt(effective), pumpSwapInt(input)), false)
	if err != nil {
		return nil, err
	}
	maxQuote, err := CalculateWithSlippageBuy(quote, slippageBasisPoints)
	if err != nil {
		return nil, err
	}
	return &BuyQuoteInputResult{Base: output, InternalQuoteWithoutFees: net, MaxQuote: maxQuote}, nil
}

// SellBaseInputInternal calculates quote received for selling base tokens on PumpSwap
func SellBaseInputInternal(
	base uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	hasCoinCreator bool,
) (*SellBaseInputResult, error) {
	fees := LegacyPumpSwapFeeBasisPoints(hasCoinCreator)
	return SellBaseInputInternalWithFees(base, slippageBasisPoints, baseReserve, quoteReserve, virtualQuoteReserves, fees)
}

func SellBaseInputInternalWithFees(
	base uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	feeBasisPoints PumpSwapFeeBasisPoints,
) (*SellBaseInputResult, error) {
	effective, err := pumpSwapReserves(baseReserve, quoteReserve, virtualQuoteReserves)
	if err != nil {
		return nil, err
	}
	raw, err := pumpSwapDiv(new(big.Int).Mul(pumpSwapInt(effective), pumpSwapInt(base)), new(big.Int).Add(pumpSwapInt(baseReserve), pumpSwapInt(base)), false)
	if err != nil {
		return nil, err
	}
	fees, lpFee, err := pumpSwapFees(raw, feeBasisPoints)
	if err != nil {
		return nil, err
	}
	if fees > raw {
		return nil, ErrFeesExceedOutput
	}
	if raw-lpFee > quoteReserve {
		return nil, errors.New("insufficient real quote reserves to cover the sell output")
	}
	final := raw - fees
	minQuote, err := PumpSwapMinimumOutput(final, slippageBasisPoints)
	if err != nil {
		return nil, err
	}
	return &SellBaseInputResult{UIQuote: final, MinQuote: minQuote, InternalQuoteAmountOut: raw}, nil
}

// SellQuoteInputInternal calculates base needed to receive quote amount on PumpSwap
func SellQuoteInputInternal(
	quote uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	hasCoinCreator bool,
) (*SellQuoteInputResult, error) {
	fees := LegacyPumpSwapFeeBasisPoints(hasCoinCreator)
	return SellQuoteInputInternalWithFees(quote, slippageBasisPoints, baseReserve, quoteReserve, virtualQuoteReserves, fees)
}

func SellQuoteInputInternalWithFees(
	quote uint64,
	slippageBasisPoints uint64,
	baseReserve uint64,
	quoteReserve uint64,
	virtualQuoteReserves *big.Int,
	feeBasisPoints PumpSwapFeeBasisPoints,
) (*SellQuoteInputResult, error) {
	effective, err := pumpSwapReserves(baseReserve, quoteReserve, virtualQuoteReserves)
	if err != nil {
		return nil, err
	}
	if quote > quoteReserve {
		return nil, ErrInsufficientReserves
	}
	sum, err := pumpSwapFeeSum(feeBasisPoints)
	if err != nil {
		return nil, err
	}
	if sum >= 10000 {
		return nil, ErrInvalidInput
	}
	raw, err := pumpSwapDiv(new(big.Int).Mul(pumpSwapInt(quote), big.NewInt(10000)), pumpSwapInt(10000-sum), true)
	if err != nil {
		return nil, err
	}
	lpFee, err := ComputeFee(raw, feeBasisPoints.LPFeeBasisPoints)
	if err != nil {
		return nil, err
	}
	if lpFee > raw || raw-lpFee > quoteReserve {
		return nil, ErrInsufficientReserves
	}
	if raw >= effective {
		return nil, ErrInvalidInput
	}
	base, err := pumpSwapDiv(new(big.Int).Mul(pumpSwapInt(baseReserve), pumpSwapInt(raw)), pumpSwapInt(effective-raw), true)
	if err != nil {
		return nil, err
	}
	minQuote, err := PumpSwapMinimumOutput(quote, slippageBasisPoints)
	if err != nil {
		return nil, err
	}
	return &SellQuoteInputResult{InternalRawQuote: raw, Base: base, MinQuote: minQuote}, nil
}

// ===== Bonk Calculations =====
// 100% from Rust: src/utils/calc/bonk.rs + src/instruction/utils/bonk.rs accounts

// Bonk Constants - 100% from Rust: src/instruction/utils/bonk.rs accounts
const (
	BonkProtocolFeeRate     uint64 = 25  // 0.25%
	BonkPlatformFeeRate     uint64 = 100 // 1%
	BonkShareFeeRate        uint64 = 0   // 0%
	BonkDefaultVirtualBase  uint64 = 1073025605596382
	BonkDefaultVirtualQuote uint64 = 30000852951
)

// ClampSlippageBasisPoints caps slippage at MaxSlippageBasisPoints (9999).
// 100% from Rust: src/utils/calc/common.rs clamp_slippage_basis_points
func ClampSlippageBasisPoints(basisPoints uint64) uint64 {
	if basisPoints > MaxSlippageBasisPoints {
		return MaxSlippageBasisPoints
	}
	return basisPoints
}

func bonkU128(v uint64) *big.Int {
	return new(big.Int).SetUint64(v)
}

func bonkFee(amount *big.Int, rate uint64) *big.Int {
	return new(big.Int).Div(new(big.Int).Mul(amount, bonkU128(rate)), bonkU128(10000))
}

// GetBonkBuyTokenAmountFromSolAmount calculates min tokens received when buying with SOL.
// 100% from Rust: src/utils/calc/bonk.rs get_buy_token_amount_from_sol_amount
func GetBonkBuyTokenAmountFromSolAmount(
	amountIn uint64,
	virtualBase uint64,
	virtualQuote uint64,
	realBase uint64,
	realQuote uint64,
	slippageBasisPoints uint64,
) uint64 {
	bps := ClampSlippageBasisPoints(slippageBasisPoints)
	amountInU128 := bonkU128(amountIn)

	protocolFee := bonkFee(amountInU128, BonkProtocolFeeRate)
	platformFee := bonkFee(amountInU128, BonkPlatformFeeRate)
	shareFee := bonkFee(amountInU128, BonkShareFeeRate)

	amountInNet := new(big.Int).Sub(amountInU128, protocolFee)
	amountInNet.Sub(amountInNet, platformFee)
	amountInNet.Sub(amountInNet, shareFee)

	inputReserve := new(big.Int).Add(bonkU128(virtualQuote), bonkU128(realQuote))
	outputReserve := new(big.Int).Sub(bonkU128(virtualBase), bonkU128(realBase))

	numerator := new(big.Int).Mul(amountInNet, outputReserve)
	denominator := new(big.Int).Add(inputReserve, amountInNet)
	if denominator.Sign() == 0 {
		return 0
	}
	amountOut := new(big.Int).Div(numerator, denominator)
	slip := new(big.Int).Div(new(big.Int).Mul(amountOut, bonkU128(bps)), bonkU128(10000))
	amountOut.Sub(amountOut, slip)
	if amountOut.Sign() < 0 {
		return 0
	}
	return amountOut.Uint64()
}

// GetBonkSellSolAmountFromTokenAmount calculates min SOL received when selling tokens.
// 100% from Rust: src/utils/calc/bonk.rs get_sell_sol_amount_from_token_amount
func GetBonkSellSolAmountFromTokenAmount(
	amountIn uint64,
	virtualBase uint64,
	virtualQuote uint64,
	realBase uint64,
	realQuote uint64,
	slippageBasisPoints uint64,
) uint64 {
	bps := ClampSlippageBasisPoints(slippageBasisPoints)
	amountInU128 := bonkU128(amountIn)

	inputReserve := new(big.Int).Sub(bonkU128(virtualBase), bonkU128(realBase))
	outputReserve := new(big.Int).Add(bonkU128(virtualQuote), bonkU128(realQuote))

	numerator := new(big.Int).Mul(amountInU128, outputReserve)
	denominator := new(big.Int).Add(inputReserve, amountInU128)
	if denominator.Sign() == 0 {
		return 0
	}
	solAmountOut := new(big.Int).Div(numerator, denominator)

	protocolFee := bonkFee(solAmountOut, BonkProtocolFeeRate)
	platformFee := bonkFee(solAmountOut, BonkPlatformFeeRate)
	shareFee := bonkFee(solAmountOut, BonkShareFeeRate)

	solAmountNet := new(big.Int).Sub(solAmountOut, protocolFee)
	solAmountNet.Sub(solAmountNet, platformFee)
	solAmountNet.Sub(solAmountNet, shareFee)

	slip := new(big.Int).Div(new(big.Int).Mul(solAmountNet, bonkU128(bps)), bonkU128(10000))
	solAmountNet.Sub(solAmountNet, slip)
	if solAmountNet.Sign() < 0 {
		return 0
	}
	return solAmountNet.Uint64()
}

// GetBonkAmountOut is kept for compatibility; prefers buy-path semantics with clamped slippage.
// Prefer GetBonkBuyTokenAmountFromSolAmount / GetBonkSellSolAmountFromTokenAmount.
func GetBonkAmountOut(
	amountIn uint64,
	protocolFeeRate uint64,
	platformFeeRate uint64,
	shareFeeRate uint64,
	virtualBase uint64,
	virtualQuote uint64,
	realBase uint64,
	realQuote uint64,
	slippageBasisPoints int,
) uint64 {
	_ = protocolFeeRate
	_ = platformFeeRate
	_ = shareFeeRate
	bps := uint64(0)
	if slippageBasisPoints > 0 {
		bps = uint64(slippageBasisPoints)
	}
	return GetBonkBuyTokenAmountFromSolAmount(
		amountIn, virtualBase, virtualQuote, realBase, realQuote, bps,
	)
}

// GetBonkAmountIn calculates input amount needed for desired output on Bonk
func GetBonkAmountIn(
	amountOut uint64,
	protocolFeeRate uint64,
	platformFeeRate uint64,
	shareFeeRate uint64,
	virtualBase uint64,
	virtualQuote uint64,
	realBase uint64,
	realQuote uint64,
) uint64 {
	_ = realBase
	_ = realQuote
	if virtualBase == 0 || virtualQuote == 0 {
		return 0
	}

	totalFeeRate := protocolFeeRate + platformFeeRate + shareFeeRate
	if totalFeeRate >= 10000 {
		return 0
	}
	amountIn := div128(mul128(amountOut, 10000), 10000-totalFeeRate)
	amountIn = div128(mul128(amountIn, virtualBase), virtualQuote)

	return amountIn
}

// GetBonkAmountInNet calculates net input amount after fees
func GetBonkAmountInNet(
	amountIn uint64,
	protocolFeeRate uint64,
	platformFeeRate uint64,
	shareFeeRate uint64,
) uint64 {
	totalFeeRate := protocolFeeRate + platformFeeRate + shareFeeRate
	return amountIn * (10000 - totalFeeRate) / 10000
}

// ===== Raydium CPMM Calculations =====

// RaydiumCPMMGetAmountOut calculates output amount for Raydium CPMM
func RaydiumCPMMGetAmountOut(
	amountIn uint64,
	inputReserve uint64,
	outputReserve uint64,
	hasFee bool,
) uint64 {
	if inputReserve == 0 || outputReserve == 0 {
		return 0
	}

	// Use 128-bit arithmetic
	numerator := mul128(amountIn, outputReserve)
	denominator := inputReserve + amountIn
	amountOut := div128(numerator, denominator)

	if hasFee {
		// Apply fee
		amountOut = amountOut * 997 / 1000 // 0.3% fee
	}

	return amountOut
}

// RaydiumCPMMGetAmountIn calculates input amount needed for Raydium CPMM
func RaydiumCPMMGetAmountIn(
	amountOut uint64,
	inputReserve uint64,
	outputReserve uint64,
	hasFee bool,
) uint64 {
	if inputReserve == 0 || outputReserve == 0 || amountOut >= outputReserve {
		return 0
	}

	if hasFee {
		amountOut = amountOut * 1000 / 997
	}

	// Use 128-bit arithmetic
	numerator := mul128(inputReserve, amountOut)
	denominator := outputReserve - amountOut
	result := div128(numerator, denominator)
	// Add 1 for ceiling division
	if numerator.Lo%denominator != 0 || numerator.Hi != 0 {
		result++
	}
	return result
}

// ===== Raydium AMM V4 Calculations =====

// RaydiumAmmV4GetAmountOut calculates output amount for Raydium AMM V4
func RaydiumAmmV4GetAmountOut(
	amountIn uint64,
	inputReserve uint64,
	outputReserve uint64,
) uint64 {
	if inputReserve == 0 || outputReserve == 0 {
		return 0
	}

	// Apply 0.25% fee - use 128-bit arithmetic
	// numerator = amountIn * 9975 * outputReserve
	numeratorFullHi, numeratorFullLo := bits.Mul64(amountIn, 9975)
	numeratorHi, numeratorLo := bits.Mul64(numeratorFullLo, outputReserve)
	// For full 128x64 multiplication, we'd need to handle numeratorFullHi
	// For Solana amounts, numeratorFullHi should be 0 (amounts < 2^64)
	_ = numeratorFullHi // Assume 0 for valid Solana amounts

	// denominator = inputReserve * 10000 + amountIn * 9975
	amountInWithFee := numeratorFullLo
	denominator := inputReserve*10000 + amountInWithFee

	return div128(&Uint128Result{Hi: numeratorHi, Lo: numeratorLo}, denominator)
}

// RaydiumAmmV4GetAmountIn calculates input amount needed for Raydium AMM V4
func RaydiumAmmV4GetAmountIn(
	amountOut uint64,
	inputReserve uint64,
	outputReserve uint64,
) uint64 {
	if inputReserve == 0 || outputReserve == 0 || amountOut >= outputReserve {
		return 0
	}

	// Use 128-bit arithmetic
	numerator := mul128(inputReserve, amountOut)
	numerator = mul128(div128(numerator, 1), 10000)
	denominator := (outputReserve - amountOut) * 9975

	result := div128(numerator, denominator)
	// Add 1 for ceiling division
	if numerator.Lo%denominator != 0 || numerator.Hi != 0 {
		result++
	}
	return result
}

// ===== Price Calculations =====

// CalculatePriceImpact calculates price impact percentage
func CalculatePriceImpact(reserveIn uint64, amountIn uint64) float64 {
	if reserveIn == 0 {
		return 0
	}
	return float64(amountIn) * 100 / float64(reserveIn)
}

// CalculatePrice calculates price from reserves
func CalculatePrice(quoteReserve uint64, baseReserve uint64, quoteDecimals uint8, baseDecimals uint8) float64 {
	if baseReserve == 0 {
		return 0
	}
	quoteAdjusted := float64(quoteReserve) / math.Pow10(int(quoteDecimals))
	baseAdjusted := float64(baseReserve) / math.Pow10(int(baseDecimals))
	return quoteAdjusted / baseAdjusted
}

// ===== Meteora DAMM V2 Calculations =====

// MeteoraSwapResult contains the result of a Meteora swap calculation
type MeteoraSwapResult struct {
	AmountOut    uint64
	MinAmountOut uint64
}

// MeteoraDammV2ComputeSwapAmount calculates swap amount for Meteora DAMM V2
// Compatibility constant-product estimate only, not a DAMM v2 fee/sqrt-price quote.
func MeteoraDammV2ComputeSwapAmount(tokenAReserve, tokenBReserve uint64, isAToB bool, amountIn, slippageBasisPoints uint64) *MeteoraSwapResult {
	input, output := tokenAReserve, tokenBReserve
	if !isAToB {
		input, output = output, input
	}
	out := MeteoraDammV2GetAmountOut(amountIn, input, output, 0)
	minimum, _ := CalculateWithSlippageSell(out, slippageBasisPoints)
	return &MeteoraSwapResult{AmountOut: out, MinAmountOut: minimum}
}

func MeteoraDammV2CalculatePrice(tokenAReserve, tokenBReserve uint64) float64 {
	if tokenAReserve == 0 {
		return 0
	}
	return float64(tokenBReserve) / float64(tokenAReserve)
}

// Exact floor sqrt of a u128 product; float64 cannot represent u64 balances.
func MeteoraDammV2CalculateLiquidity(tokenAReserve, tokenBReserve uint64) uint64 {
	product := new(big.Int).Mul(new(big.Int).SetUint64(tokenAReserve), new(big.Int).SetUint64(tokenBReserve))
	return product.Sqrt(product).Uint64()
}

// Compatibility estimates return zero for invalid fees or unrepresentable input.
func MeteoraDammV2GetAmountOut(amountIn, inputReserve, outputReserve, feeBasisPoints uint64) uint64 {
	if inputReserve == 0 || outputReserve == 0 || amountIn == 0 || feeBasisPoints >= 10000 {
		return 0
	}
	net := new(big.Int).Mul(new(big.Int).SetUint64(amountIn), new(big.Int).SetUint64(10000-feeBasisPoints))
	net.Quo(net, big.NewInt(10000))
	numerator := new(big.Int).Mul(net, new(big.Int).SetUint64(outputReserve))
	denominator := new(big.Int).Add(new(big.Int).SetUint64(inputReserve), net)
	return numerator.Quo(numerator, denominator).Uint64()
}

func MeteoraDammV2GetAmountIn(amountOut, inputReserve, outputReserve, feeBasisPoints uint64) uint64 {
	if inputReserve == 0 || outputReserve == 0 || amountOut >= outputReserve || feeBasisPoints >= 10000 {
		return 0
	}
	numerator := new(big.Int).Mul(new(big.Int).SetUint64(inputReserve), new(big.Int).SetUint64(amountOut))
	net, err := pumpSwapDiv(numerator, new(big.Int).SetUint64(outputReserve-amountOut), true)
	if err != nil {
		return 0
	}
	// First round the required net input, then invert the floored input fee.
	// Combining these ceilings can underfund the swap by one unit.
	numerator.Mul(new(big.Int).SetUint64(net), big.NewInt(10000))
	result, err := pumpSwapDiv(numerator, new(big.Int).SetUint64(10000-feeBasisPoints), true)
	if err != nil {
		return 0
	}
	return result
}

// ===== Utility Types =====

// Uint128Result holds a 128-bit result from multiplication
type Uint128Result struct {
	Hi uint64
	Lo uint64
}

// mul128 performs 128-bit multiplication of two uint64 values
func mul128(a, b uint64) *Uint128Result {
	hi, lo := bits.Mul64(a, b)
	return &Uint128Result{Hi: hi, Lo: lo}
}

// div128 divides a 128-bit value by a 64-bit value
func div128(n *Uint128Result, d uint64) uint64 {
	if d == 0 {
		return 0
	}
	quo, _ := bits.Div64(n.Hi, n.Lo, d)
	return quo
}

// add128 adds two 128-bit values
func add128(a, b *Uint128Result) *Uint128Result {
	lo, carry := bits.Add64(a.Lo, b.Lo, 0)
	hi, _ := bits.Add64(a.Hi, b.Hi, carry)
	return &Uint128Result{Hi: hi, Lo: lo}
}

// Error definitions - using CalcError for detailed error reporting
var (
	ErrInvalidReserves      = &CalcError{Code: 1, Message: "invalid reserves"}
	ErrInsufficientReserves = &CalcError{Code: 2, Message: "insufficient reserves"}
	ErrPoolDepleted         = &CalcError{Code: 3, Message: "pool depleted"}
	ErrFeesExceedOutput     = &CalcError{Code: 4, Message: "fees exceed output"}
	// ErrInvalidInputCalc is used for calculation-specific invalid input errors
	ErrInvalidInputCalc = &CalcError{Code: 5, Message: "invalid input"}
)

// CalcError represents a calculation error
type CalcError struct {
	Code    int
	Message string
}

func (e *CalcError) Error() string {
	return e.Message
}

// ===== Price Calculation Functions - from Rust: src/utils/price/bonk.rs =====

const (
	DefaultTokenDecimals = 6
	SolDecimals          = 9
)

// PriceTokenInWsol calculates the price of token in WSOL.
// 100% from Rust: src/utils/price/bonk.rs price_token_in_wsol
func PriceTokenInWsol(virtualBase, virtualQuote, realBase, realQuote uint64) float64 {
	return PriceBaseInQuote(virtualBase, virtualQuote, realBase, realQuote, DefaultTokenDecimals, SolDecimals)
}

// PriceBaseInQuote calculates the price of base in quote.
// 100% from Rust: src/utils/price/bonk.rs price_base_in_quote
func PriceBaseInQuote(virtualBase, virtualQuote, realBase, realQuote uint64, baseDecimals, quoteDecimals int) float64 {
	// Calculate decimal places difference
	decimalDiff := quoteDecimals - baseDecimals
	var decimalFactor float64
	if decimalDiff >= 0 {
		decimalFactor = math.Pow(10, float64(decimalDiff))
	} else {
		decimalFactor = 1.0 / math.Pow(10, float64(-decimalDiff))
	}

	// Calculate reserves state before price calculation
	quoteReserves := virtualQuote + realQuote
	var baseReserves uint64
	if virtualBase > realBase {
		baseReserves = virtualBase - realBase
	}

	if baseReserves == 0 {
		return 0.0
	}

	if decimalFactor == 0.0 {
		return 0.0
	}

	// Use floating point calculation to avoid precision loss
	price := (float64(quoteReserves) / float64(baseReserves)) / decimalFactor

	return price
}

// ===== Price Calculation Functions - from Rust: src/utils/price/common.rs =====

// PriceBaseInQuoteFromReserves calculates the token price in quote based on base and quote reserves.
// 100% from Rust: src/utils/price/common.rs price_base_in_quote
func PriceBaseInQuoteFromReserves(baseReserve, quoteReserve uint64, baseDecimals, quoteDecimals uint8) float64 {
	base := float64(baseReserve) / math.Pow10(int(baseDecimals))
	quote := float64(quoteReserve) / math.Pow10(int(quoteDecimals))
	if base == 0.0 {
		return 0.0
	}
	return quote / base
}

// PriceQuoteInBase calculates the token price in base based on base and quote reserves.
// 100% from Rust: src/utils/price/common.rs price_quote_in_base
func PriceQuoteInBase(baseReserve, quoteReserve uint64, baseDecimals, quoteDecimals uint8) float64 {
	base := float64(baseReserve) / math.Pow10(int(baseDecimals))
	quote := float64(quoteReserve) / math.Pow10(int(quoteDecimals))
	if quote == 0.0 {
		return 0.0
	}
	return base / quote
}

// ===== Price Calculation Functions - from Rust: src/utils/price/pumpfun.rs =====

const (
	LamportsPerSol = 1_000_000_000
	Scale          = 1_000_000_000 // PumpFun scale factor
)

// PriceTokenInSol calculates the token price in SOL based on virtual reserves.
// 100% from Rust: src/utils/price/pumpfun.rs price_token_in_sol
func PriceTokenInSol(virtualSolReserves, virtualTokenReserves uint64) float64 {
	vSol := float64(virtualSolReserves) / float64(LamportsPerSol)
	vTokens := float64(virtualTokenReserves) / float64(Scale)
	if vTokens == 0.0 {
		return 0.0
	}
	return vSol / vTokens
}

// ===== Raydium CLMM Price Calculations - from Rust: src/utils/price/raydium_clmm.rs =====

// PriceToken0InToken1 calculates the price of token0 in token1 from sqrt price.
// 100% from Rust: src/utils/price/raydium_clmm.rs price_token0_in_token1
func PriceToken0InToken1(sqrtPriceX64 uint64, decimalsToken0, decimalsToken1 uint8) float64 {
	sqrtPrice := float64(sqrtPriceX64) / float64(1<<64) // Q64.64 to float
	priceRaw := sqrtPrice * sqrtPrice                   // Price without decimal adjustment
	scale := math.Pow(10, float64(decimalsToken0)-float64(decimalsToken1))
	return priceRaw * scale
}

// PriceToken1InToken0 calculates the price of token1 in token0 from sqrt price.
// 100% from Rust: src/utils/price/raydium_clmm.rs price_token1_in_token0
func PriceToken1InToken0(sqrtPriceX64 uint64, decimalsToken0, decimalsToken1 uint8) float64 {
	if sqrtPriceX64 == 0 {
		return 0.0
	}
	return 1.0 / PriceToken0InToken1(sqrtPriceX64, decimalsToken0, decimalsToken1)
}

// PumpSwapMinimumOutput matches the official SDK: floor the final protected output.
func PumpSwapMinimumOutput(amount, bps uint64) (uint64, error) {
	product := new(big.Int).Mul(new(big.Int).SetUint64(amount), new(big.Int).SetUint64(10000-ClampSlippageBasisPoints(bps)))
	return product.Div(product, big.NewInt(10000)).Uint64(), nil
}
