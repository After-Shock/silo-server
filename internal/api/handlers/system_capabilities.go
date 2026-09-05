package handlers

import "net/http"

// SystemCapabilitiesHandler reports implemented administrative integration
// contracts. The router must protect it with acting-admin authorization.
func SystemCapabilitiesHandler(brandingAvailable bool) http.Handler {
	capabilities := []string{"users.identity.v1"}
	if brandingAvailable {
		capabilities = append(capabilities, "branding.v1")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, struct {
			APIVersion   string   `json:"api_version"`
			Capabilities []string `json:"capabilities"`
		}{APIVersion: "1", Capabilities: capabilities})
	})
}
