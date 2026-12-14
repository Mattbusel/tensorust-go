// Package feed is the Go client for the Tensorust US Restricted Parties API
// (https://feed.tensorust.com): screen businesses against DoD 1260H,
// Section 889, the FCC Covered List, UFLPA, BIOSECURE and OFAC, including
// owned or controlled affiliates, with signed evidence records.
//
// The types and methods in feed.gen.go are generated from
// https://feed.tensorust.com/openapi.json. New adds the base URL, the
// Bearer key (argument, else TENSORUST_FEED_API_KEY, else TENSORUST_API_KEY)
// and the User-Agent.
//
//	c, err := feed.New("") // key from TENSORUST_FEED_API_KEY
//	if err != nil {
//		log.Fatal(err)
//	}
//	r, err := c.ScreenWithResponse(ctx, &feed.ScreenParams{Name: "Huawei Technologies"})
//	if err != nil {
//		log.Fatal(err)
//	}
//	if r.JSON200 != nil {
//		for _, res := range r.JSON200.Results {
//			fmt.Println(res.Decision)
//		}
//	}
//
// Get a key: https://tensorust.com/restricted-parties?channel=sdk
package feed
