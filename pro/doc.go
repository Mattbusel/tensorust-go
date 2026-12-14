// Package pro is the Go client for the Tensorust Pro API, one API served on
// four hosts: SBOM Attest Pro (sbom.tensorust.com, the default), llm-budget
// Pro (budget.tensorust.com), fin-primitives Pro (fin.tensorust.com) and
// CoreScout Team (scout.tensorust.com). Use the product's own host with
// WithBaseURL(BudgetBaseURL), WithBaseURL(FinBaseURL) or
// WithBaseURL(ScoutBaseURL).
//
// The types and methods in pro.gen.go are generated from
// https://sbom.tensorust.com/openapi.json. New adds the base URL, the Bearer
// key (argument, else TENSORUST_PRO_API_KEY, else TENSORUST_API_KEY) and the
// User-Agent.
//
//	c, err := pro.New("") // key from TENSORUST_PRO_API_KEY
//	if err != nil {
//		log.Fatal(err)
//	}
//	r, err := c.AccountGetMeWithResponse(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	switch {
//	case r.JSON200 != nil:
//		fmt.Printf("%+v\n", *r.JSON200)
//	case r.JSON401 != nil:
//		fmt.Println("auth:", r.JSON401.Error)
//	}
//
// Get a key: https://sbom.tensorust.com/api/checkout?product=sbom&plan=pro&channel=sdk
package pro
