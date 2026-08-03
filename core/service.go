package main

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"

	arupa "github.com/SteelDrEgg/arupa-sdk/golang"
	arupawasm "github.com/SteelDrEgg/arupa-sdk/golang/wasm"
)

const (
	serviceName       = "reverse-proxy"
	proxiesAPIPath    = "/reverse-proxy/api/proxies"
	checkAPIPath      = "/reverse-proxy/api/check"
	entryRoutePath    = "/reverse-proxy/pages/"
	proxyTransportTag = "managed-proxy."
)

var authenticatedAccess = arupa.AccessPolicy{RequireAuth: true}

type reverseProxyService struct {
	sdk       *arupawasm.Service
	params    arupa.ParamsClient
	registrar arupa.ResourceRegistrar

	updateMu    sync.Mutex
	configs     map[string]proxyConfig
	issues      map[string][]registrationIssue
	diagnostics []paramsDiagnostic
}

func newReverseProxyService() *reverseProxyService {
	service := &reverseProxyService{
		configs: make(map[string]proxyConfig),
		issues:  make(map[string][]registrationIssue),
	}
	service.sdk = &arupawasm.Service{
		Info:       arupa.ServiceInfo{Name: serviceName, Version: pluginVersion},
		Handler:    http.HandlerFunc(service.handleHTTP),
		OnRegister: service.configure,
	}
	service.params = service.sdk
	service.registrar = service.sdk
	return service
}

func (s *reverseProxyService) configure(ctx context.Context) error {
	if s.registrar == nil {
		return fmt.Errorf("reverse-proxy: resource registrar is not configured")
	}

	for _, transport := range []arupa.Transport{
		{ID: "http", Type: arupa.TransportHTTP},
		{ID: "pages", Type: arupa.TransportStatic, StaticSource: "ui/build"},
	} {
		result, err := s.registrar.RegisterTransport(ctx, transport)
		if err := requireRegistration("register "+transport.ID+" transport", result, err); err != nil {
			return err
		}
	}
	result, err := s.registrar.RegisterRoutes(ctx, controlRoutes())
	if err := requireRegistration("register control routes", result, err); err != nil {
		return err
	}

	configs, diagnostics := parseProxyParams(s.sdk.InitialParams())
	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	s.diagnostics = diagnostics
	for _, diagnostic := range diagnostics {
		s.warnf(ctx, "Params key %q ignored: %s", diagnostic.Key, diagnostic.Message)
	}
	s.registerConfiguredProxies(ctx, configs)
	_ = s.sdk.LogInfo(ctx, fmt.Sprintf(
		"reverse-proxy: registered version=%q proxies=%d diagnostics=%d",
		pluginVersion,
		len(configs),
		len(diagnostics),
	))
	return nil
}

func (s *reverseProxyService) registerConfiguredProxies(ctx context.Context, configs []proxyConfig) {
	for _, config := range configs {
		issues := s.registerProxy(ctx, config)
		s.configs[config.Name] = cloneProxy(config)
		s.issues[config.Name] = issues
	}
}

func controlRoutes() []arupa.Route {
	return []arupa.Route{
		{ID: "proxies-read", TransportID: "http", HTTP: &arupa.HTTPRoute{Method: http.MethodGet, Pattern: proxiesAPIPath, Access: authenticatedAccess}},
		{ID: "proxies-create", TransportID: "http", HTTP: &arupa.HTTPRoute{Method: http.MethodPost, Pattern: proxiesAPIPath, Access: authenticatedAccess}},
		{ID: "proxies-update", TransportID: "http", HTTP: &arupa.HTTPRoute{Method: http.MethodPut, Pattern: proxiesAPIPath, Access: authenticatedAccess}},
		{ID: "proxies-delete", TransportID: "http", HTTP: &arupa.HTTPRoute{Method: http.MethodDelete, Pattern: proxiesAPIPath, Access: authenticatedAccess}},
		{ID: "proxies-check", TransportID: "http", HTTP: &arupa.HTTPRoute{Method: http.MethodPost, Pattern: checkAPIPath, Access: authenticatedAccess}},
		{ID: "entry", TransportID: "pages", HTTP: &arupa.HTTPRoute{Method: http.MethodGet, Pattern: entryRoutePath, Access: authenticatedAccess, Rewrite: arupa.RewriteRule{Prefix: true, Location: true}}},
	}
}

func requireRegistration(operation string, result arupa.RegistrationResult, err error) error {
	if err != nil {
		return fmt.Errorf("reverse-proxy: %s: %w", operation, err)
	}
	if result.Successful() {
		return nil
	}
	details := strings.TrimSpace(result.Message)
	if details == "" {
		details = fmt.Sprintf("degraded=%t failures=%v", result.Degraded, result.Failures)
	}
	return fmt.Errorf("reverse-proxy: %s: %s", operation, details)
}

func (s *reverseProxyService) registerProxy(ctx context.Context, config proxyConfig) []registrationIssue {
	transport := proxyTransport(config)
	result, err := s.registrar.RegisterTransport(ctx, transport)
	issues := registrationIssues(transport.ID, result, err)
	for _, issue := range issues {
		s.logRegistrationIssue(ctx, config.Name, issue)
	}
	if err != nil || !result.Successful() && !containsString(result.Registered, transport.ID) {
		return issues
	}

	routes := proxyRoutes(config)
	result, err = s.registrar.RegisterRoutes(ctx, routes)
	routeIssues := registrationIssues("", result, err)
	issues = append(issues, routeIssues...)
	for _, issue := range routeIssues {
		s.logRegistrationIssue(ctx, config.Name, issue)
	}
	return issues
}

func proxyTransport(config proxyConfig) arupa.Transport {
	target := arupa.ProxyTarget{
		Network: config.Upstream.Network,
		Address: config.Upstream.Address,
		Scheme:  config.Upstream.Scheme,
	}
	return arupa.Transport{
		ID:    proxyTransportID(config.Name),
		Type:  arupa.TransportProxy,
		Proxy: &target,
	}
}

func proxyRoutes(config proxyConfig) []arupa.Route {
	routes := make([]arupa.Route, 0, len(config.Routes))
	for index, route := range config.Routes {
		routes = append(routes, arupa.Route{
			ID:          proxyRouteID(config.Name, index+1),
			TransportID: proxyTransportID(config.Name),
			HTTP: &arupa.HTTPRoute{
				Method:  route.Method,
				Pattern: route.Pattern,
				Rewrite: arupa.RewriteRule{Prefix: route.RewritePrefix, Location: route.RewriteLocation},
				Access:  route.Access.policy(),
			},
		})
	}
	return routes
}

func proxyTransportID(name string) string {
	return proxyTransportTag + name
}

func proxyRouteID(name string, index int) string {
	return fmt.Sprintf("%s%s.route%d", proxyTransportTag, name, index)
}

func (s *reverseProxyService) unregisterProxy(ctx context.Context, config proxyConfig) {
	ids := make([]string, 0, len(config.Routes))
	for index := range config.Routes {
		ids = append(ids, proxyRouteID(config.Name, index+1))
	}
	if len(ids) > 0 {
		result, err := s.registrar.UnregisterRoutes(ctx, ids)
		for _, issue := range registrationIssues("", result, err) {
			s.warnf(ctx, "cleanup proxy=%q resource=%q: %s", config.Name, issue.ResourceID, issue.Message)
		}
	}
	result, err := s.registrar.UnregisterTransport(ctx, proxyTransportID(config.Name))
	for _, issue := range registrationIssues(proxyTransportID(config.Name), result, err) {
		s.warnf(ctx, "cleanup proxy=%q resource=%q: %s", config.Name, issue.ResourceID, issue.Message)
	}
}

func registrationIssues(fallbackID string, result arupa.RegistrationResult, err error) []registrationIssue {
	issues := make([]registrationIssue, 0, len(result.Failures)+1)
	if err != nil {
		issues = append(issues, newRegistrationIssue(fallbackID, err.Error()))
	}
	for _, failure := range result.Failures {
		id := strings.TrimSpace(failure.ID)
		if id == "" {
			id = fallbackID
		}
		issues = append(issues, newRegistrationIssue(id, failure.Error))
	}
	if len(result.Failures) == 0 && strings.TrimSpace(result.Message) != "" {
		issues = append(issues, newRegistrationIssue(fallbackID, result.Message))
	} else if len(issues) == 0 && result.Degraded {
		issues = append(issues, newRegistrationIssue(fallbackID, "kernel reported degraded registration"))
	}
	return issues
}

func newRegistrationIssue(id, message string) registrationIssue {
	lower := strings.ToLower(message)
	conflict := strings.Contains(lower, "conflict") ||
		strings.Contains(lower, "already owned") ||
		strings.Contains(lower, "already registered") ||
		strings.Contains(lower, "reserved by")
	return registrationIssue{ResourceID: id, Message: strings.TrimSpace(message), Conflict: conflict}
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func (s *reverseProxyService) logRegistrationIssue(ctx context.Context, name string, issue registrationIssue) {
	kind := "failure"
	if issue.Conflict {
		kind = "conflict"
	}
	s.warnf(ctx, "registration %s proxy=%q resource=%q: %s", kind, name, issue.ResourceID, issue.Message)
}

func (s *reverseProxyService) warnf(ctx context.Context, format string, args ...any) {
	if s.sdk != nil {
		_ = s.sdk.LogWarn(ctx, "reverse-proxy: "+fmt.Sprintf(format, args...))
	}
}

func sortedProxyViews(configs map[string]proxyConfig, issues map[string][]registrationIssue) []proxyView {
	views := make([]proxyView, 0, len(configs))
	for name, config := range configs {
		views = append(views, proxyView{proxyConfig: cloneProxy(config), Issues: cloneIssues(issues[name])})
	}
	sort.Slice(views, func(i, j int) bool {
		return strings.ToLower(views[i].Name) < strings.ToLower(views[j].Name)
	})
	return views
}
