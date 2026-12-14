// Package router is the Go client for the Tensorust Spend Router
// (https://router.tensorust.com): per-request model selection that holds
// answer quality at the lowest cost, with gateway aliases for OpenRouter,
// Vercel AI Gateway, LiteLLM, Bedrock and Cloudflare, plus a grounding check
// that flags answers stating numbers or names their source does not contain.
// Your provider keys never leave your process: you call the chosen model.
//
// The types and methods in router.gen.go are generated from
// https://router.tensorust.com/openapi.json. New adds the base URL, the
// Bearer key (argument, else TENSORUST_ROUTER_API_KEY) and the User-Agent.
//
//	c, err := router.New("") // key from TENSORUST_ROUTER_API_KEY; none = demo
//	if err != nil {
//		log.Fatal(err)
//	}
//	prompt := "Summarize this contract clause in one line."
//	r, err := c.RouteWithResponse(ctx, router.RouteJSONRequestBody{Prompt: &prompt})
//	if err != nil {
//		log.Fatal(err)
//	}
//	if r.JSON200 != nil && r.JSON200.Model != nil {
//		fmt.Println(*r.JSON200.Model)
//	}
//
// Get a key: https://router.tensorust.com/api/checkout?plan=pro&channel=sdk
package router
