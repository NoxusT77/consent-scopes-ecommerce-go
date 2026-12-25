package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProcessOrderEventRequiresOrderID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"ok":true,"data":{"result":true}}`))
	}))
	defer server.Close()
	client := &ConsentClient{BaseURL: server.URL, Key: "test", HTTP: server.Client()}
	for _, orderID := range []string{"", "o-9"} {
		result, err := processOrderEvent(OrderEvent{"u-7", orderID, "essential"}, client)
		if orderID == "" {
			if err == nil || result != "" {
				t.Fatalf("missing order ID released: result=%q, err=%v", result, err)
			}
		} else if err != nil || result != "released essential for order o-9" {
			t.Fatalf("valid order: result=%q, err=%v", result, err)
		}
	}
}

func TestAllowedOrderEvent(t *testing.T) {
	tests := []struct {
		name    string
		event   OrderEvent
		granted map[string]bool
		want    bool
	}{
		{"essential granted", OrderEvent{"u-7", "o-9", "essential"}, map[string]bool{"essential": true}, true},
		{"marketing revoked", OrderEvent{"u-7", "o-9", "marketing"}, map[string]bool{"marketing": false}, false},
		{"receipt missing order", OrderEvent{"u-7", "", "analytics"}, map[string]bool{"analytics": true}, false},
		{"updates granted", OrderEvent{"u-7", "o-9", "third_party"}, map[string]bool{"third_party": true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := allowed(tt.event, tt.granted); got != tt.want {
				t.Fatalf("allowed() = %v, want %v", got, tt.want)
			}
		})
	}
}
