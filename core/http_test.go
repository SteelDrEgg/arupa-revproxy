package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	arupa "github.com/SteelDrEgg/arupa-sdk/golang"
)

func TestProxiesAPIRequiresAuthentication(t *testing.T) {
	service := &reverseProxyService{
		params:    &memoryParams{values: make(map[string]string)},
		configs:   make(map[string]proxyConfig),
		issues:    make(map[string][]registrationIssue),
		registrar: &fakeRegistrar{},
	}
	response, err := arupa.ServeHTTP(context.Background(), arupa.HTTPRequest{
		Method: http.MethodGet,
		Path:   proxiesAPIPath,
	}, http.HandlerFunc(service.handleHTTP))
	if err != nil {
		t.Fatal(err)
	}
	if response.Status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Status, http.StatusUnauthorized)
	}
}

func TestProxiesAPIListsPersistedConfig(t *testing.T) {
	config := testProxy("demo", "/demo/")
	values, err := encodeProxyParams(config)
	if err != nil {
		t.Fatal(err)
	}
	service := &reverseProxyService{
		params:    &memoryParams{values: values},
		configs:   make(map[string]proxyConfig),
		issues:    make(map[string][]registrationIssue),
		registrar: &fakeRegistrar{},
	}
	response, err := arupa.ServeHTTP(context.Background(), arupa.HTTPRequest{
		Method: http.MethodGet,
		Path:   proxiesAPIPath,
		User:   &arupa.User{Username: "operator"},
	}, http.HandlerFunc(service.handleHTTP))
	if err != nil {
		t.Fatal(err)
	}
	if response.Status != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Status, response.Body)
	}
	var payload struct {
		Success bool `json:"success"`
		Data    struct {
			Proxies []proxyView `json:"proxies"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body, &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Success || len(payload.Data.Proxies) != 1 || payload.Data.Proxies[0].Name != "demo" {
		t.Fatalf("payload = %#v", payload)
	}
}
