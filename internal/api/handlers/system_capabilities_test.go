package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestSystemCapabilitiesAdvertisesOnlyImplementedContracts(t *testing.T) {
	for _, branding := range []bool{false, true} {
		rec := httptest.NewRecorder()
		SystemCapabilitiesHandler(branding).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/system/capabilities", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var result struct {
			APIVersion   string   `json:"api_version"`
			Capabilities []string `json:"capabilities"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		want := []string{"users.identity.v1"}
		if branding {
			want = append(want, "branding.v1")
		}
		if result.APIVersion != "1" || !reflect.DeepEqual(result.Capabilities, want) {
			t.Fatalf("unexpected capabilities: %+v", result)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("capabilities must not be cached across deployments")
		}
	}
}
