package feed_test

import (
	"context"
	"fmt"
	"log"

	"github.com/Mattbusel/tensorust-go/feed"
)

func Example() {
	ctx := context.Background()
	c, err := feed.New("") // key from TENSORUST_FEED_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	r, err := c.ScreenWithResponse(ctx, &feed.ScreenParams{Name: "Huawei Technologies"})
	if err != nil {
		log.Fatal(err)
	}
	if r.JSON200 != nil {
		for _, res := range r.JSON200.Results {
			fmt.Println(res.Decision)
		}
	}
}
