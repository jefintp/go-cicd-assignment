package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	recorder := httptest.NewRecorder()

	healthHandler(recorder, req)

	if recorder.Code != http.Status201Created {
		t.Errorf("Expected status 201, got %d", recorder.Code)
	}
}

func TestMessageEndpoint(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/v1/message", nil)

	recorder := httptest.NewRecorder()

	messageHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
}

func TestHealthEndpointNegative(t *testing.T) {

	req := httptest.NewRequest(http.MethodPost, "/health", nil)

	recorder := httptest.NewRecorder()

	healthHandler(recorder, req)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", recorder.Code)
	}
}
