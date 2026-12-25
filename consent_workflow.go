package main

import "fmt"

type OrderEvent struct {
	UserID   string
	OrderID  string
	Category string
}

func allowed(event OrderEvent, granted map[string]bool) bool {
	return event.UserID != "" && event.OrderID != "" && granted[event.Category]
}
func processOrderEvent(event OrderEvent, client *ConsentClient) (string, error) {
	granted, err := client.Check(event.UserID, event.Category)
	if err != nil {
		return "", err
	}
	if !allowed(event, map[string]bool{event.Category: granted}) {
		return "", fmt.Errorf("consent required for %s", event.Category)
	}
	return "released " + event.Category + " for order " + event.OrderID, nil
}
