# Changelog

## v0.1.0 (2026-12-14)

First release.

- Typed clients generated from the published OpenAPI specs for four APIs:
  `feed` (US Restricted Parties), `prices` (llm-prices Pro), `uas` (UAS Pro)
  and `pro` (SBOM Attest Pro, llm-budget Pro, fin-primitives Pro, CoreScout Team).
- `New(apiKey, opts...)` in every package: production base URL, Bearer key
  from the argument or environment, `User-Agent: tensorust-go/0.1.0`.
- `go generate ./...` rebuilds every client from `specs/`.
