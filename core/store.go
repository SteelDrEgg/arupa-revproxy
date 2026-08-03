package main

import (
	"context"
	"fmt"
	"strings"

	arupa "github.com/SteelDrEgg/arupa-sdk/golang"
)

type configValidationError struct {
	message string
}

func (e *configValidationError) Error() string { return e.message }

type duplicateProxyError struct {
	name string
}

func (e *duplicateProxyError) Error() string {
	return fmt.Sprintf("proxy %q already exists", e.name)
}

type proxyNotFoundError struct {
	name string
}

func (e *proxyNotFoundError) Error() string {
	return fmt.Sprintf("proxy %q was not found", e.name)
}

func (s *reverseProxyService) listProxies(ctx context.Context) ([]proxyView, []paramsDiagnostic, error) {
	if s.params == nil {
		return nil, nil, fmt.Errorf("reverse-proxy Params client is not configured")
	}
	s.updateMu.Lock()
	defer s.updateMu.Unlock()

	params, err := s.params.Params(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("read reverse-proxy Params: %w", err)
	}
	configs, diagnostics := parseProxyParams(params)
	s.configs = make(map[string]proxyConfig, len(configs))
	for _, config := range configs {
		s.configs[config.Name] = cloneProxy(config)
	}
	for name := range s.issues {
		if _, exists := s.configs[name]; !exists {
			delete(s.issues, name)
		}
	}
	s.diagnostics = append([]paramsDiagnostic(nil), diagnostics...)
	return sortedProxyViews(s.configs, s.issues), append([]paramsDiagnostic(nil), diagnostics...), nil
}

func (s *reverseProxyService) createProxy(ctx context.Context, config proxyConfig) (proxyView, error) {
	return s.saveProxy(ctx, config, true)
}

func (s *reverseProxyService) updateProxy(ctx context.Context, config proxyConfig) (proxyView, error) {
	return s.saveProxy(ctx, config, false)
}

func (s *reverseProxyService) saveProxy(ctx context.Context, config proxyConfig, create bool) (proxyView, error) {
	if s.params == nil || s.registrar == nil {
		return proxyView{}, fmt.Errorf("reverse-proxy service dependencies are not configured")
	}
	config = cloneProxy(config)
	if err := validateProxy(&config); err != nil {
		return proxyView{}, &configValidationError{message: err.Error()}
	}

	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	params, err := s.params.Params(ctx)
	if err != nil {
		return proxyView{}, fmt.Errorf("read reverse-proxy Params: %w", err)
	}
	current, _ := parseProxyParams(params)
	existing, found := findProxy(current, config.Name)
	hasKeys := len(proxyParamKeys(params, config.Name)) > 0
	if create && hasKeys {
		return proxyView{}, &duplicateProxyError{name: config.Name}
	}
	if !create && !found {
		return proxyView{}, &proxyNotFoundError{name: config.Name}
	}
	if create && len(current) >= maxProxies {
		return proxyView{}, &configValidationError{message: fmt.Sprintf("at most %d proxies are allowed", maxProxies)}
	}

	encoded, err := encodeProxyParams(config)
	if err != nil {
		return proxyView{}, err
	}
	patch := arupa.ParamsPatch{Set: encoded, Delete: proxyParamKeys(params, config.Name)}
	if err := s.params.PatchParams(ctx, patch); err != nil {
		return proxyView{}, fmt.Errorf("update reverse-proxy Params: %w", err)
	}
	if found {
		s.unregisterProxy(ctx, existing)
	}
	issues := s.registerProxy(ctx, config)
	s.configs[config.Name] = cloneProxy(config)
	s.issues[config.Name] = cloneIssues(issues)
	return proxyView{proxyConfig: cloneProxy(config), Issues: cloneIssues(issues)}, nil
}

func (s *reverseProxyService) deleteProxy(ctx context.Context, name string) error {
	if s.params == nil || s.registrar == nil {
		return fmt.Errorf("reverse-proxy service dependencies are not configured")
	}
	name = strings.TrimSpace(name)
	if err := validateProxyName(name); err != nil {
		return &configValidationError{message: "name: " + err.Error()}
	}

	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	params, err := s.params.Params(ctx)
	if err != nil {
		return fmt.Errorf("read reverse-proxy Params: %w", err)
	}
	configs, _ := parseProxyParams(params)
	existing, found := findProxy(configs, name)
	keys := proxyParamKeys(params, name)
	if !found && len(keys) == 0 {
		return &proxyNotFoundError{name: name}
	}
	if err := s.params.PatchParams(ctx, arupa.ParamsPatch{Delete: keys}); err != nil {
		return fmt.Errorf("delete reverse-proxy Params: %w", err)
	}
	if found {
		s.unregisterProxy(ctx, existing)
	}
	delete(s.configs, name)
	delete(s.issues, name)
	return nil
}

func (s *reverseProxyService) checkProxy(ctx context.Context, name string) (proxyView, error) {
	if s.params == nil || s.registrar == nil {
		return proxyView{}, fmt.Errorf("reverse-proxy service dependencies are not configured")
	}
	name = strings.TrimSpace(name)
	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	params, err := s.params.Params(ctx)
	if err != nil {
		return proxyView{}, fmt.Errorf("read reverse-proxy Params: %w", err)
	}
	configs, _ := parseProxyParams(params)
	config, found := findProxy(configs, name)
	if !found {
		return proxyView{}, &proxyNotFoundError{name: name}
	}
	s.unregisterProxy(ctx, config)
	issues := s.registerProxy(ctx, config)
	s.configs[name] = cloneProxy(config)
	s.issues[name] = cloneIssues(issues)
	return proxyView{proxyConfig: cloneProxy(config), Issues: cloneIssues(issues)}, nil
}

func findProxy(configs []proxyConfig, name string) (proxyConfig, bool) {
	for _, config := range configs {
		if config.Name == name {
			return cloneProxy(config), true
		}
	}
	return proxyConfig{}, false
}
