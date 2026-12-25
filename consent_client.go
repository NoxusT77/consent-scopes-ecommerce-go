package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}
type InfraiError struct {
	Status int
	Body   json.RawMessage
}

func (e *InfraiError) Error() string {
	return fmt.Sprintf("infrai response rejected (http %d): %s", e.Status, string(e.Body))
}

type ConsentClient struct {
	BaseURL string
	Key     string
	HTTP    *http.Client
}

func NewConsentClient() (*ConsentClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, errors.New("INFRAI_API_KEY is required")
	}
	return &ConsentClient{BaseURL: "https://api.infrai.cc", Key: key, HTTP: &http.Client{Timeout: 15 * time.Second}}, nil
}

func (c *ConsentClient) request(method, path string, body any) (envelope, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return envelope{}, err
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequest(method, c.BaseURL+path, bytes.NewReader(payload))
		if err != nil {
			return envelope{}, err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return envelope{}, err
		}
		data, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return envelope{}, readErr
		}
		var env envelope
		if err := json.Unmarshal(data, &env); err != nil {
			return envelope{}, fmt.Errorf("decode response: %w", err)
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			wait := time.Duration(1<<attempt) * 200 * time.Millisecond
			if value := resp.Header.Get("Retry-After"); value != "" {
				if seconds, parseErr := strconv.Atoi(value); parseErr == nil {
					wait = time.Duration(seconds) * time.Second
				}
			}
			time.Sleep(wait)
			continue
		}
		if !env.OK {
			return env, &InfraiError{Status: resp.StatusCode, Body: env.Error}
		}
		return env, nil
	}
	return envelope{}, errors.New("request retry budget exhausted")
}

func (c *ConsentClient) Check(userID, category string) (bool, error) {
	env, err := c.request(http.MethodGet, "/v1/auth/consent/check/"+userID+"/"+category, nil)
	if err != nil {
		return false, err
	}
	var result struct {
		Result bool `json:"result"`
	}
	if err := json.Unmarshal(env.Data, &result); err != nil {
		return false, err
	}
	return result.Result, nil
}
func (c *ConsentClient) Grant(userID, category string) error {
	_, err := c.request(http.MethodPost, "/v1/auth/consent/grant/"+userID, map[string]any{"category": category})
	return err
}
func (c *ConsentClient) Revoke(userID, category string) error {
	_, err := c.request(http.MethodPost, "/v1/auth/consent/revoke/"+userID, map[string]any{"category": category})
	return err
}

// The capability marker mirrors the documented name: infrai.auth.consent.check.
