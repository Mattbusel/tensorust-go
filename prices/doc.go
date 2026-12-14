// Package prices is the Go client for the llm-prices Pro API
// (https://prices.tensorust.com): hourly-refreshed LLM API prices for every
// major provider, per-model history, a change log, signed webhook alerts and
// a cost engine that prices real usage and finds the cheapest model mix.
//
// The types and methods in prices.gen.go are generated from
// https://prices.tensorust.com/openapi.json. New adds the base URL, the
// Bearer key (argument, else TENSORUST_PRICES_API_KEY, else
// TENSORUST_API_KEY) and the User-Agent.
//
//	c, err := prices.New("") // key from TENSORUST_PRICES_API_KEY
//	if err != nil {
//		log.Fatal(err)
//	}
//	r, err := c.GetPriceWithResponse(ctx, "openai", "gpt-4o")
//	if err != nil {
//		log.Fatal(err)
//	}
//	if r.JSON200 != nil {
//		fmt.Printf("%+v\n", *r.JSON200)
//	}
//
// Get a key: https://prices.tensorust.com/checkout?plan=pro&interval=month&channel=sdk
package prices
