# sol-trade-sdk-golang v12.0.1

Released December 8, 2026.

## Changes

Correct the outdated zero-rate Pump block0 documentation (0xfnzero/sol-trade-sdk#126). Mainnet Global was verified at 100 bps on December 6, 2026; always read the live rate. Clarify that event/manual parameters need both fee context and the immutable curve creation/exemption fields. Missing context still retains legacy zero-tax behavior and may produce overestimated output and tight-slippage failures. No RPC is added to the hot path and the rate is not hardcoded.

Extend native-language V1/V2/V3 buy/sell regression coverage to the observed 100 bps tax. Preserve payer-specific creator exemption.

Also includes the previously unpublished block0 quote support, Pump/PumpSwap protocol recipient rotation and removal of Lunar Lander, Solami and NextBlock providers. Migrate retired provider configurations to supported providers.

## Migration

Go users must update go.mod and all imports from github.com/0xfnzero/sol-trade-sdk-golang/v11 to github.com/0xfnzero/sol-trade-sdk-golang/v12.

## Validation

Native-language regression suites passed, including block0 buy/sell limits and creator exemption. Package builds and Go v12 external-consumer validation were exercised. No live transaction was broadcast.
