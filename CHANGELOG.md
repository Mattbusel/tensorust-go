# Changelog


## v0.4.0 - 2026-12-14

- `feed`: global sanctions screening. `KybCheckWithResponse` (POST /v1/kyb) screens a company, its owners and
  officers against the OFAC SDN and non-SDN, UN Security Council, EU, UK, Canada and Australia sanctions lists and
  the US restricted lists, with the OFAC 50 Percent Rule and the EU and UK ownership-and-control tests.
  `GlobalListsWithResponse`, `GlobalChangesWithResponse` and `GlobalAsOfWithResponse` (Global Pro).

## v0.3.0 (2026-12-14)

- New package `spend`: typed client for AI Spend (spend.tensorust.com), generated from
  https://spend.tensorust.com/openapi.json. `spend.Audit` runs the free audit of an OpenAI
  or Anthropic usage export, AWS CUR (Bedrock), Google Cloud billing export (Vertex AI),
  Azure cost export or OpenRouter activity and returns the monthly spend and savings found,
  no key. With a plan key (`TENSORUST_SPEND_API_KEY`): overview, savings, anomalies,
  budgets, lease/settle/record, connections, uploads, sync, route, reports.
- `User-Agent: tensorust-go/0.3.0`.

## v0.2.0 (2026-12-14)

- New package `router`: typed client for the Spend Router (router.tensorust.com),
  generated from its OpenAPI spec: `Route`, `ReportUsage`, `GetUsage`, `Decide`,
  `CheckGrounding`, `ListModels`, `GetBenchmark`. Key from `TENSORUST_ROUTER_API_KEY`
  only; without one, routing and grounding run as the keyless demo.
- `User-Agent: tensorust-go/0.2.0`.

## v0.1.0 (2026-12-14)

First release.

- Typed clients generated from the published OpenAPI specs for four APIs:
  `feed` (US Restricted Parties), `prices` (llm-prices Pro), `uas` (UAS Pro)
  and `pro` (SBOM Attest Pro, llm-budget Pro, fin-primitives Pro, CoreScout Team).
- `New(apiKey, opts...)` in every package: production base URL, Bearer key
  from the argument or environment, `User-Agent: tensorust-go/0.1.0`.
- `go generate ./...` rebuilds every client from `specs/`.
