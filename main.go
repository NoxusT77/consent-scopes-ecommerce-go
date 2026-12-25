package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintf(os.Stderr, "usage: %s USER_ID ORDER_ID CATEGORY\n", os.Args[0])
		os.Exit(2)
	}
	client, err := NewConsentClient()
	if err != nil {
		log.Fatal(err)
	}
	result, err := processOrderEvent(OrderEvent{UserID: os.Args[1], OrderID: os.Args[2], Category: os.Args[3]}, client)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
