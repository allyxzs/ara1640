package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ara1640"`) { t.Fatalf("health %d %s", rec.Code, rec.Body) }
}
func TestDemoAndPost(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 { t.Fatalf("demo %d", rec.Code) }
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"star_temp_k": 5800, "wavelength_nm": 656.3, "velocity_km_s": 120, "metallicity_dex": -0.2}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "wien_peak_nm") { t.Fatalf("post %d %s", rec.Code, rec.Body) }
}
func TestIndexTrilingual(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "I18N") { t.Fatalf("index %d", rec.Code) }
}
