package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	arupa "github.com/SteelDrEgg/arupa-sdk/golang"
)

func (s *reverseProxyService) handleHTTP(writer http.ResponseWriter, request *http.Request) {
	valid := request.URL.Path == proxiesAPIPath &&
		(request.Method == http.MethodGet || request.Method == http.MethodPost || request.Method == http.MethodPut || request.Method == http.MethodDelete) ||
		request.URL.Path == checkAPIPath && request.Method == http.MethodPost
	if !valid {
		writeJSON(writer, http.StatusNotFound, map[string]any{"success": false, "message": "Not found"})
		return
	}
	if _, authenticated := arupa.UserFromContext(request.Context()); !authenticated {
		writeJSON(writer, http.StatusUnauthorized, map[string]any{"success": false, "message": "Not authenticated"})
		return
	}

	if request.URL.Path == checkAPIPath {
		s.handleCheck(writer, request)
		return
	}
	switch request.Method {
	case http.MethodGet:
		s.handleList(writer, request)
	case http.MethodPost:
		s.handleSave(writer, request, true)
	case http.MethodPut:
		s.handleSave(writer, request, false)
	case http.MethodDelete:
		s.handleDelete(writer, request)
	}
}

func (s *reverseProxyService) handleList(writer http.ResponseWriter, request *http.Request) {
	proxies, diagnostics, err := s.listProxies(request.Context())
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]any{"success": false, "message": "Failed to load proxies"})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"success": true,
		"data":    map[string]any{"proxies": proxies, "diagnostics": diagnostics},
	})
}

func (s *reverseProxyService) handleSave(writer http.ResponseWriter, request *http.Request, create bool) {
	var config proxyConfig
	if err := decodeJSONBody(request, 256<<10, &config); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]any{"success": false, "message": "Invalid proxy configuration"})
		return
	}
	var view proxyView
	var err error
	if create {
		view, err = s.createProxy(request.Context(), config)
	} else {
		view, err = s.updateProxy(request.Context(), config)
	}
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	status := http.StatusOK
	if create {
		status = http.StatusCreated
	}
	writeJSON(writer, status, map[string]any{"success": true, "data": map[string]any{"proxy": view}})
}

func (s *reverseProxyService) handleDelete(writer http.ResponseWriter, request *http.Request) {
	name := strings.TrimSpace(request.URL.Query().Get("name"))
	if name == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]any{"success": false, "message": "Proxy name is required"})
		return
	}
	if err := s.deleteProxy(request.Context(), name); err != nil {
		writeServiceError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"success": true})
}

func (s *reverseProxyService) handleCheck(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		Name string `json:"name"`
	}
	if err := decodeJSONBody(request, 8<<10, &payload); err != nil || strings.TrimSpace(payload.Name) == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]any{"success": false, "message": "Proxy name is required"})
		return
	}
	view, err := s.checkProxy(request.Context(), payload.Name)
	if err != nil {
		writeServiceError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"success": true, "data": map[string]any{"proxy": view}})
}

func writeServiceError(writer http.ResponseWriter, err error) {
	var validation *configValidationError
	var duplicate *duplicateProxyError
	var notFound *proxyNotFoundError
	switch {
	case errors.As(err, &validation):
		writeJSON(writer, http.StatusBadRequest, map[string]any{"success": false, "message": validation.Error()})
	case errors.As(err, &duplicate):
		writeJSON(writer, http.StatusConflict, map[string]any{"success": false, "message": duplicate.Error()})
	case errors.As(err, &notFound):
		writeJSON(writer, http.StatusNotFound, map[string]any{"success": false, "message": notFound.Error()})
	default:
		writeJSON(writer, http.StatusInternalServerError, map[string]any{"success": false, "message": "Failed to update proxy"})
	}
}

func decodeJSONBody(request *http.Request, limit int64, destination any) error {
	decoder := json.NewDecoder(io.LimitReader(request.Body, limit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); errors.Is(err, io.EOF) {
		return nil
	} else if err == nil {
		return errors.New("multiple JSON values")
	} else {
		return err
	}
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(payload)
}
