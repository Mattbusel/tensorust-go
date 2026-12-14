// Package spend is the Go client for AI Spend (https://spend.tensorust.com):
// AI/LLM spend management across OpenAI, Anthropic, AWS Bedrock, Google
// Vertex AI, Azure OpenAI and OpenRouter: spend by team, project and API key,
// anomaly alerts, budgets enforced against provider billing, savings priced
// to the cent and routing to cheaper models.
//
// The types and methods in spend.gen.go are generated from
// https://spend.tensorust.com/openapi.json. New adds the base URL, the Bearer
// key (argument, else TENSORUST_SPEND_API_KEY) and the User-Agent.
//
// The audit is free and needs no key:
//
//	c, err := spend.New("")
//	if err != nil {
//		log.Fatal(err)
//	}
//	export, _ := os.ReadFile("usage.csv")
//	r, err := spend.Audit(ctx, c, export)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("$%.2f a month, $%.2f a month can be saved\n", r.MonthlyUSD, r.SavingsFoundMonthlyUSD)
//
// Plan key for the line-item savings plan, attribution, alerts and budgets:
// https://spend.tensorust.com/checkout?plan=team&channel=sdk-go
package spend
