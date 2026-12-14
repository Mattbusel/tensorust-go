package uas_test

import (
	"context"
	"fmt"
	"log"

	"github.com/Mattbusel/tensorust-go/uas"
)

func Example() {
	ctx := context.Background()
	c, err := uas.New("") // key from TENSORUST_UAS_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	alt := 60.0
	r, err := c.AirspaceCheckWithResponse(ctx, nil, uas.AirspaceCheckRequest{
		Points: []uas.AirspacePoint{{Lat: 38.8977, Lon: -77.0365, AltM: &alt}},
	})
	if err != nil {
		log.Fatal(err)
	}
	if r.JSON200 != nil {
		for _, h := range r.JSON200.Hits {
			fmt.Println(h.Severity, h.Name)
		}
	}
}
