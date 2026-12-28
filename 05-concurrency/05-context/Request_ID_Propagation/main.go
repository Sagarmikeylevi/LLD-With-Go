package main

import (
	"context"
	"fmt"
)

type ctxKey string

const reqIDKey ctxKey = "requestID"

func main() {
	ctx := context.WithValue(context.Background(), reqIDKey, "req-7a3f")
	handleHTTP(ctx)
}

func handleHTTP(ctx context.Context) {
	reqID := ctx.Value(reqIDKey).(string)
	printReqID("HandleHTTP", reqID)
	processOrder(ctx)
}

func processOrder(ctx context.Context) {
	reqID := ctx.Value(reqIDKey).(string)
	printReqID("ProcessOrder", reqID)
	chargePayment(ctx)
}

func chargePayment(ctx context.Context) {
	reqID := ctx.Value(reqIDKey).(string)
	printReqID("ChargePayment", reqID)
}

func printReqID(layer string, reqID string) {
	fmt.Printf("[%s] handling request %s\n", layer, reqID)
}
