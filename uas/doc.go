// Package uas is the Go client for the Tensorust UAS Pro API
// (https://uas.tensorust.com): drone Remote ID fusion with spoofing
// detection, live airspace and TFR checks, protected zones with signed
// alerts, flight history, Cursor-on-Target feeds and MISB video metadata.
//
// The types and methods in uas.gen.go are generated from
// https://uas.tensorust.com/openapi.json. New adds the base URL, the Bearer
// key (argument, else TENSORUST_UAS_API_KEY, else TENSORUST_API_KEY) and the
// User-Agent.
//
//	c, err := uas.New("") // key from TENSORUST_UAS_API_KEY
//	if err != nil {
//		log.Fatal(err)
//	}
//	alt := 60.0
//	r, err := c.AirspaceCheckWithResponse(ctx, nil, uas.AirspaceCheckRequest{
//		Points: []uas.AirspacePoint{{Lat: 38.8977, Lon: -77.0365, AltM: &alt}},
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	if r.JSON200 != nil {
//		for _, h := range r.JSON200.Hits {
//			fmt.Println(h.Severity, h.Name)
//		}
//	}
//
// Get a key: https://uas.tensorust.com/api/checkout?plan=pro&channel=sdk
package uas
