package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	arupa "github.com/SteelDrEgg/arupa-sdk/golang"
)

func TestProxyParamsRoundTrip(t *testing.T) {
	config := proxyConfig{
		Name: "grafana.prod",
		Upstream: upstreamConfig{
			Network: arupa.ProxyTCP,
			Address: "127.0.0.1:3000",
			Scheme:  "https",
		},
		Routes: []routeConfig{
			{Method: "GET", Pattern: "/grafana/", RewritePrefix: true, RewriteLocation: true, Access: accessConfig{Kind: accessPublic}},
			{Method: "POST", Pattern: "/grafana/api/", Access: accessConfig{Kind: accessLogin}},
			{Pattern: "/grafana/admin/", Access: accessConfig{Kind: accessGroup, Group: "operators"}},
		},
	}
	if err := validateProxy(&config); err != nil {
		t.Fatal(err)
	}
	params, err := encodeProxyParams(config)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"proxy.grafana.prod.upstream",
		"proxy.grafana.prod.route1",
		"proxy.grafana.prod.route2",
		"proxy.grafana.prod.route3",
	} {
		if _, ok := params[key]; !ok {
			t.Errorf("missing Params key %q", key)
		}
	}
	parsed, diagnostics := parseProxyParams(params)
	if len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %#v", diagnostics)
	}
	if len(parsed) != 1 || !reflect.DeepEqual(parsed[0], config) {
		t.Fatalf("round trip = %#v, want %#v", parsed, config)
	}
}

func TestParseProxyParamsSortsNumericRoutes(t *testing.T) {
	params := map[string]string{
		"proxy.demo.upstream": `{"network":"unix","address":"/run/demo.sock","scheme":"http"}`,
		"proxy.demo.route10":  `{"pattern":"/ten/","access":{"require_auth":true}}`,
		"proxy.demo.route2":   `{"pattern":"/two/","access":{}}`,
	}
	parsed, diagnostics := parseProxyParams(params)
	if len(diagnostics) != 0 || len(parsed) != 1 {
		t.Fatalf("parsed=%#v diagnostics=%#v", parsed, diagnostics)
	}
	if got := []string{parsed[0].Routes[0].Pattern, parsed[0].Routes[1].Pattern}; !reflect.DeepEqual(got, []string{"/two/", "/ten/"}) {
		t.Fatalf("route order = %v", got)
	}
}

func TestValidateProxyRejectsInvalidRouteAccess(t *testing.T) {
	config := proxyConfig{
		Name:     "demo",
		Upstream: upstreamConfig{Network: arupa.ProxyUnix, Address: "/run/demo.sock", Scheme: "http"},
		Routes:   []routeConfig{{Pattern: "/demo/", Access: accessConfig{Kind: accessGroup}}},
	}
	err := validateProxy(&config)
	if err == nil || !strings.Contains(err.Error(), "group name is required") {
		t.Fatalf("validate error = %v", err)
	}
}

func TestRegistrationIssueRecognizesKernelConflict(t *testing.T) {
	issue := newRegistrationIssue("route1", `path "/demo/" is already owned by service "other"`)
	if !issue.Conflict {
		t.Fatalf("issue should be marked as conflict: %#v", issue)
	}
}

func TestProxyViewJSONFlattensConfigAndUsesEmptyIssuesArray(t *testing.T) {
	encoded, err := json.Marshal(proxyView{proxyConfig: testProxy("demo", "/demo/"), Issues: cloneIssues(nil)})
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["name"] != "demo" {
		t.Fatalf("name = %#v in %s", payload["name"], encoded)
	}
	issues, ok := payload["issues"].([]any)
	if !ok || len(issues) != 0 {
		t.Fatalf("issues = %#v in %s", payload["issues"], encoded)
	}
}
