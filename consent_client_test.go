package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckRetriesRejected429(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"ok":false,"error":{"code":"RATE_LIMITED"}}`))
			return
		}
		w.Write([]byte(`{"ok":true,"data":{"result":true}}`))
	}))
	defer server.Close()
	client := ConsentClient{BaseURL: server.URL, Key: "test", HTTP: server.Client()}
	granted, err := client.Check("test-user", "essential")
	if err != nil || !granted || attempts != 2 {
		t.Fatalf("Check() = %v, %v; attempts = %d", granted, err, attempts)
	}
}
