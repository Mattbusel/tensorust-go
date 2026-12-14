package prices_test

import (
	"context"
	"fmt"
	"log"

	"github.com/Mattbusel/tensorust-go/prices"
)

func Example() {
	ctx := context.Background()
	c, err := prices.New("") // key from TENSORUST_PRICES_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	r, err := c.GetPriceWithResponse(ctx, "openai", "gpt-4o")
	if err != nil {
		log.Fatal(err)
	}
	if r.JSON200 != nil {
		fmt.Printf("%+v\n", *r.JSON200)
	}
}
