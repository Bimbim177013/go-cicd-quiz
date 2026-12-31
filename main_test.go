package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	homeHandler(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, seharusnya 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "CI/CD Golang") {
		t.Errorf("isi respons tidak sesuai: %q", rec.Body.String())
	}
}

func TestHealthHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	healthHandler(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Body.String() != "OK" {
		t.Errorf("respons = %q, seharusnya OK", rec.Body.String())
	}
}
