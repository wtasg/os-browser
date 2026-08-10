package api

import (
	"encoding/json"
	"net/http"
)

// handleSettingsGet returns all user_settings entries as a JSON object
// keyed by setting name.
func (s *Server) handleSettingsGet(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	settings, err := s.store.ListSettings(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// handleSettingsPut merges the JSON object from the request body into
// user_settings, storing each value as-is, and returns the updated settings.
func (s *Server) handleSettingsPut(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	var updates map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeBadRequest(w, "", "invalid JSON body")
		return
	}
	for key, raw := range updates {
		if err := s.store.SetSetting(r.Context(), key, raw); err != nil {
			writeError(w, "", err)
			return
		}
	}
	settings, err := s.store.ListSettings(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, settings)
}
