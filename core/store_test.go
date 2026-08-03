package main

import (
	"context"
	"reflect"
	"slices"
	"testing"

	arupa "github.com/SteelDrEgg/arupa-sdk/golang"
)

type memoryParams struct {
	values  map[string]string
	patches []arupa.ParamsPatch
}

func (m *memoryParams) Params(context.Context) (map[string]string, error) {
	return arupa.CloneParams(m.values), nil
}

func (m *memoryParams) PatchParams(_ context.Context, patch arupa.ParamsPatch) error {
	m.patches = append(m.patches, patch)
	for _, key := range patch.Delete {
		delete(m.values, key)
	}
	for key, value := range patch.Set {
		m.values[key] = value
	}
	return nil
}

type fakeRegistrar struct {
	transports           []arupa.Transport
	routeBatches         [][]arupa.Route
	unregisterRoutes     [][]string
	unregisterTransports []string
	routeResults         []arupa.RegistrationResult
}

func (f *fakeRegistrar) RegisterTransport(_ context.Context, transport arupa.Transport) (arupa.RegistrationResult, error) {
	f.transports = append(f.transports, transport)
	return arupa.RegistrationResult{Registered: []string{transport.ID}}, nil
}

func (f *fakeRegistrar) UnregisterTransport(_ context.Context, id string) (arupa.RegistrationResult, error) {
	f.unregisterTransports = append(f.unregisterTransports, id)
	return arupa.RegistrationResult{Registered: []string{id}}, nil
}

func (f *fakeRegistrar) RegisterRoutes(_ context.Context, routes []arupa.Route) (arupa.RegistrationResult, error) {
	f.routeBatches = append(f.routeBatches, append([]arupa.Route(nil), routes...))
	if len(f.routeResults) > 0 {
		result := f.routeResults[0]
		f.routeResults = f.routeResults[1:]
		return result, nil
	}
	registered := make([]string, 0, len(routes))
	for _, route := range routes {
		registered = append(registered, route.ID)
	}
	return arupa.RegistrationResult{Registered: registered}, nil
}

func (f *fakeRegistrar) UnregisterRoutes(_ context.Context, ids []string) (arupa.RegistrationResult, error) {
	f.unregisterRoutes = append(f.unregisterRoutes, append([]string(nil), ids...))
	return arupa.RegistrationResult{Registered: append([]string(nil), ids...)}, nil
}

func testProxy(name, pattern string) proxyConfig {
	return proxyConfig{
		Name:     name,
		Upstream: upstreamConfig{Network: arupa.ProxyTCP, Address: "127.0.0.1:8080", Scheme: "http"},
		Routes:   []routeConfig{{Pattern: pattern, Access: accessConfig{Kind: accessLogin}}},
	}
}

func TestCreateProxyPersistsParamsAndReturnsConflict(t *testing.T) {
	params := &memoryParams{values: make(map[string]string)}
	registrar := &fakeRegistrar{routeResults: []arupa.RegistrationResult{{
		Failures: []arupa.RegistrationFailure{{
			ID:    proxyRouteID("demo", 1),
			Error: `path "/demo/" is already owned by service "other"`,
		}},
	}}}
	service := &reverseProxyService{
		params: params, registrar: registrar,
		configs: make(map[string]proxyConfig), issues: make(map[string][]registrationIssue),
	}
	view, err := service.createProxy(context.Background(), testProxy("demo", "/demo/"))
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Issues) != 1 || !view.Issues[0].Conflict {
		t.Fatalf("issues = %#v", view.Issues)
	}
	wantKeys := []string{"proxy.demo.route1", "proxy.demo.upstream"}
	gotKeys := sortedKeys(params.values)
	if !reflect.DeepEqual(gotKeys, wantKeys) {
		t.Fatalf("Params keys = %v, want %v", gotKeys, wantKeys)
	}
	if len(registrar.transports) != 1 || len(registrar.routeBatches) != 1 {
		t.Fatalf("registrations transports=%d route_batches=%d", len(registrar.transports), len(registrar.routeBatches))
	}
}

func TestRegisterConfiguredProxiesContinuesAfterConflict(t *testing.T) {
	first := testProxy("first", "/shared/")
	second := testProxy("second", "/second/")
	registrar := &fakeRegistrar{routeResults: []arupa.RegistrationResult{
		{Failures: []arupa.RegistrationFailure{{ID: proxyRouteID("first", 1), Error: "route conflicts with existing route"}}},
		{Registered: []string{proxyRouteID("second", 1)}},
	}}
	service := &reverseProxyService{
		registrar: registrar,
		configs:   make(map[string]proxyConfig), issues: make(map[string][]registrationIssue),
	}
	service.registerConfiguredProxies(context.Background(), []proxyConfig{first, second})
	if len(registrar.transports) != 2 || len(registrar.routeBatches) != 2 {
		t.Fatalf("registration stopped: transports=%d batches=%d", len(registrar.transports), len(registrar.routeBatches))
	}
	if len(service.issues["first"]) != 1 || !service.issues["first"][0].Conflict {
		t.Fatalf("first issues = %#v", service.issues["first"])
	}
	if len(service.issues["second"]) != 0 {
		t.Fatalf("second issues = %#v", service.issues["second"])
	}
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
