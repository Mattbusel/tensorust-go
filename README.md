# tensorust-go

Official Go SDK for Tensorust APIs. Typed clients generated from each API's
OpenAPI spec, plus a one-line constructor that sets the base URL, your key and
the User-Agent.

| Package | API | Spec | Get a key |
|---|---|---|---|
| `feed` | US Restricted Parties | [openapi.json](https://feed.tensorust.com/openapi.json) | [tensorust.com/restricted-parties](https://tensorust.com/restricted-parties?channel=sdk) |
| `prices` | llm-prices Pro | [openapi.json](https://prices.tensorust.com/openapi.json) | [Pro checkout](https://prices.tensorust.com/checkout?plan=pro&interval=month&channel=sdk) |
| `uas` | UAS Pro | [openapi.json](https://uas.tensorust.com/openapi.json) | [Pro checkout](https://uas.tensorust.com/api/checkout?plan=pro&channel=sdk) |
| `pro` | SBOM Attest Pro, llm-budget Pro, fin-primitives Pro, CoreScout Team | [openapi.json](https://sbom.tensorust.com/openapi.json) | [SBOM Attest Pro checkout](https://sbom.tensorust.com/api/checkout?product=sbom&plan=pro&channel=sdk) |

## Install

```bash
go get github.com/Mattbusel/tensorust-go@latest
```

Go 1.26 or later.

## Keys

`New("")` reads the key from the environment: `TENSORUST_FEED_API_KEY`,
`TENSORUST_PRICES_API_KEY`, `TENSORUST_UAS_API_KEY` or `TENSORUST_PRO_API_KEY`,
then `TENSORUST_API_KEY`. Pass a key to `New` to override. Every request sends
`Authorization: Bearer <key>`.

Each method returns a response with `StatusCode()`, the raw `Body`, and one
typed field per documented status (`JSON200`, `JSON401`, `JSON402`, ...).

## Examples

### Restricted parties screening

```go
c, err := feed.New("")
r, err := c.ScreenWithResponse(ctx, &feed.ScreenParams{Name: "Huawei Technologies"})
for _, res := range r.JSON200.Results {
	fmt.Println(res.Decision)
}
```

### LLM prices

```go
c, err := prices.New("")
r, err := c.GetPriceWithResponse(ctx, "openai", "gpt-4o")
fmt.Printf("%+v\n", *r.JSON200)
```

### UAS airspace check

```go
c, err := uas.New("")
alt := 60.0
r, err := c.AirspaceCheckWithResponse(ctx, nil, uas.AirspaceCheckRequest{
	Points: []uas.AirspacePoint{{Lat: 38.8977, Lon: -77.0365, AltM: &alt}},
})
for _, h := range r.JSON200.Hits {
	fmt.Println(h.Severity, h.Name)
}
```

### Pro (SBOM Attest, llm-budget, fin-primitives, CoreScout)

```go
c, err := pro.New("")                                  // SBOM Attest Pro
b, err := pro.New("", pro.WithBaseURL(pro.BudgetBaseURL)) // llm-budget Pro
r, err := c.AccountGetMeWithResponse(ctx)
if r.JSON401 != nil {
	fmt.Println(r.JSON401.Error)
}
```

## Options

`New` accepts the generated options: `WithBaseURL`, `WithHTTPClient` and
`WithRequestEditorFn`.

## Development

```bash
go generate ./...   # rebuild clients from specs/
go test ./...       # unit tests
TENSORUST_LIVE=1 go test ./...   # also call production (needs keys in env)
```

## License

MIT, Tensorust LLC.
