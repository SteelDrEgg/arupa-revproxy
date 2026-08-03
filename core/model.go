package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	arupa "github.com/SteelDrEgg/arupa-sdk/golang"
)

const (
	proxyParamPrefix = "proxy."
	upstreamSuffix   = ".upstream"
	routeSuffix      = ".route"
	maxProxies       = 100
	maxRoutes        = 50
	maxNameRunes     = 80
	maxGroupRunes    = 128
)

type accessKind string

const (
	accessPublic accessKind = "public"
	accessLogin  accessKind = "login"
	accessGroup  accessKind = "group"
)

type accessConfig struct {
	Kind  accessKind `json:"kind"`
	Group string     `json:"group,omitempty"`
}

type upstreamConfig struct {
	Network arupa.ProxyNetwork `json:"network"`
	Address string             `json:"address"`
	Scheme  string             `json:"scheme"`
}

type routeConfig struct {
	Method          string       `json:"method"`
	Pattern         string       `json:"pattern"`
	RewritePrefix   bool         `json:"rewrite_prefix"`
	RewriteLocation bool         `json:"rewrite_location"`
	Access          accessConfig `json:"access"`
}

type proxyConfig struct {
	Name     string         `json:"name"`
	Upstream upstreamConfig `json:"upstream"`
	Routes   []routeConfig  `json:"routes"`
}

type registrationIssue struct {
	ResourceID string `json:"resource_id"`
	Message    string `json:"message"`
	Conflict   bool   `json:"conflict"`
}

type proxyView struct {
	proxyConfig
	Issues []registrationIssue `json:"issues"`
}

type paramsDiagnostic struct {
	Key     string `json:"key"`
	Message string `json:"message"`
}

type storedHTTPRoute struct {
	Method  string             `json:"method,omitempty"`
	Pattern string             `json:"pattern"`
	Rewrite arupa.RewriteRule  `json:"rewrite,omitempty"`
	Access  arupa.AccessPolicy `json:"access,omitempty"`
}

type routeValue struct {
	index int
	value routeConfig
}

func parseProxyParams(params map[string]string) ([]proxyConfig, []paramsDiagnostic) {
	type partial struct {
		upstream *upstreamConfig
		routes   []routeValue
	}
	byName := make(map[string]*partial)
	diagnostics := make([]paramsDiagnostic, 0)

	for key, raw := range params {
		name, field, index, ok := parseProxyParamKey(key)
		if !ok {
			continue
		}
		candidate := byName[name]
		if candidate == nil {
			candidate = &partial{}
			byName[name] = candidate
		}
		switch field {
		case "upstream":
			var upstream upstreamConfig
			if err := json.Unmarshal([]byte(raw), &upstream); err != nil {
				diagnostics = append(diagnostics, paramsDiagnostic{Key: key, Message: "invalid upstream JSON: " + err.Error()})
				continue
			}
			candidate.upstream = &upstream
		case "route":
			var stored storedHTTPRoute
			if err := json.Unmarshal([]byte(raw), &stored); err != nil {
				diagnostics = append(diagnostics, paramsDiagnostic{Key: key, Message: "invalid route JSON: " + err.Error()})
				continue
			}
			candidate.routes = append(candidate.routes, routeValue{
				index: index,
				value: routeConfig{
					Method:          stored.Method,
					Pattern:         stored.Pattern,
					RewritePrefix:   stored.Rewrite.Prefix,
					RewriteLocation: stored.Rewrite.Location,
					Access:          accessConfigFromPolicy(stored.Access),
				},
			})
		}
	}

	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})

	proxies := make([]proxyConfig, 0, len(names))
	for _, name := range names {
		candidate := byName[name]
		if candidate.upstream == nil {
			diagnostics = append(diagnostics, paramsDiagnostic{
				Key:     proxyParamPrefix + name + upstreamSuffix,
				Message: "missing upstream",
			})
			continue
		}
		sort.Slice(candidate.routes, func(i, j int) bool { return candidate.routes[i].index < candidate.routes[j].index })
		routes := make([]routeConfig, 0, len(candidate.routes))
		for _, route := range candidate.routes {
			routes = append(routes, route.value)
		}
		config := proxyConfig{Name: name, Upstream: *candidate.upstream, Routes: routes}
		if err := validateProxy(&config); err != nil {
			diagnostics = append(diagnostics, paramsDiagnostic{
				Key:     proxyParamPrefix + name,
				Message: err.Error(),
			})
			continue
		}
		proxies = append(proxies, config)
	}
	sort.Slice(diagnostics, func(i, j int) bool { return diagnostics[i].Key < diagnostics[j].Key })
	return proxies, diagnostics
}

func parseProxyParamKey(key string) (name, field string, index int, ok bool) {
	if !strings.HasPrefix(key, proxyParamPrefix) {
		return "", "", 0, false
	}
	rest := strings.TrimPrefix(key, proxyParamPrefix)
	if strings.HasSuffix(rest, upstreamSuffix) {
		name = strings.TrimSuffix(rest, upstreamSuffix)
		return name, "upstream", 0, strings.TrimSpace(name) != ""
	}
	position := strings.LastIndex(rest, routeSuffix)
	if position <= 0 {
		return "", "", 0, false
	}
	index, err := strconv.Atoi(rest[position+len(routeSuffix):])
	if err != nil || index < 1 {
		return "", "", 0, false
	}
	name = rest[:position]
	return name, "route", index, strings.TrimSpace(name) != ""
}

func encodeProxyParams(config proxyConfig) (map[string]string, error) {
	upstream, err := json.Marshal(config.Upstream)
	if err != nil {
		return nil, fmt.Errorf("encode upstream: %w", err)
	}
	values := map[string]string{
		proxyParamPrefix + config.Name + upstreamSuffix: string(upstream),
	}
	for index, route := range config.Routes {
		stored := storedHTTPRoute{
			Method:  route.Method,
			Pattern: route.Pattern,
			Rewrite: arupa.RewriteRule{Prefix: route.RewritePrefix, Location: route.RewriteLocation},
			Access:  route.Access.policy(),
		}
		encoded, err := json.Marshal(stored)
		if err != nil {
			return nil, fmt.Errorf("encode route %d: %w", index+1, err)
		}
		values[fmt.Sprintf("%s%s%s%d", proxyParamPrefix, config.Name, routeSuffix, index+1)] = string(encoded)
	}
	return values, nil
}

func proxyParamKeys(params map[string]string, name string) []string {
	keys := make([]string, 0)
	for key := range params {
		candidate, _, _, ok := parseProxyParamKey(key)
		if ok && candidate == name {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func validateProxy(config *proxyConfig) error {
	config.Name = strings.TrimSpace(config.Name)
	config.Upstream.Address = strings.TrimSpace(config.Upstream.Address)
	config.Upstream.Scheme = strings.ToLower(strings.TrimSpace(config.Upstream.Scheme))
	if err := validateProxyName(config.Name); err != nil {
		return fmt.Errorf("name: %w", err)
	}
	if config.Upstream.Network != arupa.ProxyTCP && config.Upstream.Network != arupa.ProxyUnix {
		return fmt.Errorf("upstream network must be tcp or unix")
	}
	target := arupa.ProxyTarget{
		Network: config.Upstream.Network,
		Address: config.Upstream.Address,
		Scheme:  config.Upstream.Scheme,
	}
	if err := target.Validate(); err != nil {
		return fmt.Errorf("upstream: %w", err)
	}
	if strings.Contains(config.Upstream.Address, "://") {
		return fmt.Errorf("upstream address must not include a URL scheme")
	}
	if len(config.Routes) == 0 {
		return fmt.Errorf("at least one route is required")
	}
	if len(config.Routes) > maxRoutes {
		return fmt.Errorf("at most %d routes are allowed", maxRoutes)
	}
	for index := range config.Routes {
		route := &config.Routes[index]
		route.Method = strings.ToUpper(strings.TrimSpace(route.Method))
		route.Pattern = strings.TrimSpace(route.Pattern)
		route.Access.Kind = accessKind(strings.ToLower(strings.TrimSpace(string(route.Access.Kind))))
		route.Access.Group = strings.TrimSpace(route.Access.Group)
		if route.Pattern == "" || !strings.HasPrefix(route.Pattern, "/") {
			return fmt.Errorf("route %d pattern must start with /", index+1)
		}
		parsed, err := url.ParseRequestURI(route.Pattern)
		if err != nil || parsed.Path != route.Pattern || parsed.RawQuery != "" || parsed.Fragment != "" {
			return fmt.Errorf("route %d pattern must be a local path without query or fragment", index+1)
		}
		if route.Method != "" && !validHTTPMethod(route.Method) {
			return fmt.Errorf("route %d method is not supported", index+1)
		}
		if route.RewriteLocation && !route.RewritePrefix {
			return fmt.Errorf("route %d location rewrite requires prefix rewrite", index+1)
		}
		if err := route.Access.validate(); err != nil {
			return fmt.Errorf("route %d access: %w", index+1, err)
		}
	}
	return nil
}

func validateProxyName(name string) error {
	if name == "" {
		return fmt.Errorf("is required")
	}
	if name == "." || name == ".." || strings.ContainsAny(name, `/\\`) {
		return fmt.Errorf("must not contain path separators or equal . or ..")
	}
	if !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return fmt.Errorf("contains invalid characters")
	}
	if utf8.RuneCountInString(name) > maxNameRunes {
		return fmt.Errorf("must be at most %d characters", maxNameRunes)
	}
	return nil
}

func validHTTPMethod(method string) bool {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE":
		return true
	default:
		return false
	}
}

func (access *accessConfig) validate() error {
	switch access.Kind {
	case accessPublic, accessLogin:
		access.Group = ""
	case accessGroup:
		if access.Group == "" {
			return fmt.Errorf("group name is required")
		}
		if utf8.RuneCountInString(access.Group) > maxGroupRunes || strings.IndexFunc(access.Group, unicode.IsControl) >= 0 {
			return fmt.Errorf("group name is invalid")
		}
	default:
		return fmt.Errorf("kind must be public, login, or group")
	}
	return nil
}

func (access accessConfig) policy() arupa.AccessPolicy {
	switch access.Kind {
	case accessLogin:
		return arupa.AccessPolicy{RequireAuth: true}
	case accessGroup:
		return arupa.AccessPolicy{RequireAuth: true, Groups: []string{access.Group}}
	default:
		return arupa.AccessPolicy{}
	}
}

func accessConfigFromPolicy(policy arupa.AccessPolicy) accessConfig {
	if len(policy.Groups) > 0 {
		return accessConfig{Kind: accessGroup, Group: policy.Groups[0]}
	}
	if policy.RequireAuth {
		return accessConfig{Kind: accessLogin}
	}
	return accessConfig{Kind: accessPublic}
}

func cloneProxy(config proxyConfig) proxyConfig {
	config.Routes = append([]routeConfig(nil), config.Routes...)
	return config
}

func cloneIssues(issues []registrationIssue) []registrationIssue {
	return append([]registrationIssue{}, issues...)
}
