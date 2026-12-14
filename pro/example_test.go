package pro_test

import (
	"context"
	"fmt"
	"log"

	"github.com/Mattbusel/tensorust-go/pro"
)

func Example() {
	ctx := context.Background()
	c, err := pro.New("") // key from TENSORUST_PRO_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	r, err := c.AccountGetMeWithResponse(ctx)
	if err != nil {
		log.Fatal(err)
	}
	switch {
	case r.JSON200 != nil:
		fmt.Printf("%+v\n", *r.JSON200)
	case r.JSON401 != nil:
		fmt.Println("auth:", r.JSON401.Error)
	}
}

func Example_budget() {
	c, err := pro.New("", pro.WithBaseURL(pro.BudgetBaseURL)) // llm-budget Pro host
	if err != nil {
		log.Fatal(err)
	}
	_ = c
}
