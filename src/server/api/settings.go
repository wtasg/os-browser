package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Settings is the typed application settings model (plan.md §12). The
// database stores each key as an individual JSONB row in user_settings; the
// API layer owns typing, defaults, and validation.
type Settings struct {
	ShowHidden        bool   `json:"show_hidden"`
	DefaultView       string `json:"default_view"`
	DefaultSearchMode string `json:"default_search_mode"`
	MaxSearchResults  int    `json:"max_search_results"`
}

// settingsDefaults are defined centrally and applied whenever a key has not
// been persisted (plan.md §12).
var settingsDefaults = Settings{
	ShowHidden:        false,
	DefaultView:       "list",
	DefaultSearchMode: "filename",
	MaxSearchResults:  100,
}

var (
	validDefaultViews       = map[string]bool{"list": true, "tree": true, "directory": true}
	validDefaultSearchModes = map[string]bool{"filename": true, "text": true}
	validMaxSearchResults   = map[int]bool{50: true, 100: true, 250: true, 500: true}
)

// settingsKeys is the complete set of persisted keys. Any key outside this
// set is rejected on PUT (plan.md §12: "Only expose settings backed by actual
// application behavior").
var settingsKeys = map[string]bool{
	"show_hidden":         true,
	"default_view":        true,
	"default_search_mode": true,
	"max_search_results":  true,
}

// settingsUpdate mirrors Settings with pointer fields so PUT can distinguish
// an absent key (nil) from an explicit value.
type settingsUpdate struct {
	ShowHidden        *bool   `json:"show_hidden"`
	DefaultView       *string `json:"default_view"`
	DefaultSearchMode *string `json:"default_search_mode"`
	MaxSearchResults  *int    `json:"max_search_results"`
}

// loadSettings merges the persisted rows over the centralized defaults and
// returns the complete typed model. Unknown persisted keys are ignored, and a
// persisted value that fails to decode or fails validation is dropped in
// favor of the default — GET always returns every field with a valid value.
func (s *Server) loadSettings(r *http.Request) (Settings, error) {
	rows, err := s.store.ListSettings(r.Context())
	if err != nil {
		return Settings{}, err
	}

	settings := settingsDefaults
	for key, raw := range rows {
		switch key {
		case "show_hidden":
			var v bool
			if json.Unmarshal(raw, &v) == nil {
				settings.ShowHidden = v
			}
		case "default_view":
			var v string
			if json.Unmarshal(raw, &v) == nil && validDefaultViews[v] {
				settings.DefaultView = v
			}
		case "default_search_mode":
			var v string
			if json.Unmarshal(raw, &v) == nil && validDefaultSearchModes[v] {
				settings.DefaultSearchMode = v
			}
		case "max_search_results":
			var v int
			if json.Unmarshal(raw, &v) == nil && validMaxSearchResults[v] {
				settings.MaxSearchResults = v
			}
		}
	}
	return settings, nil
}

// handleSettingsGet returns the complete typed settings model — all four
// fields always present, defaults applied for any unpersisted key.
func (s *Server) handleSettingsGet(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}
	settings, err := s.loadSettings(r)
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// handleSettingsPut validates the request body — full model or a subset of
// keys — persists each provided key, and returns the resulting merged model.
// Unknown keys and invalid values are rejected before anything is written.
func (s *Server) handleSettingsPut(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeError(w, "", errStoreUnavailable)
		return
	}

	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeBadRequest(w, "", "invalid JSON body")
		return
	}
	for key := range raw {
		if !settingsKeys[key] {
			writeBadRequest(w, "", "unsupported setting key: "+key)
			return
		}
	}

	update, err := decodeSettingsUpdate(raw)
	if err != nil {
		writeBadRequest(w, "", err.Error())
		return
	}

	for key, value := range settingsUpdateValues(update) {
		if err := s.store.SetSetting(r.Context(), key, value); err != nil {
			writeError(w, "", err)
			return
		}
	}

	settings, err := s.loadSettings(r)
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// decodeSettingsUpdate decodes the raw key/value body into the pointer-typed
// update struct, validating each provided field against the allowed sets.
func decodeSettingsUpdate(raw map[string]json.RawMessage) (*settingsUpdate, error) {
	update := &settingsUpdate{}

	if v, ok := raw["show_hidden"]; ok {
		var decoded bool
		if err := json.Unmarshal(v, &decoded); err != nil {
			return nil, fmt.Errorf("show_hidden must be a boolean")
		}
		update.ShowHidden = &decoded
	}

	if v, ok := raw["default_view"]; ok {
		var decoded string
		if err := json.Unmarshal(v, &decoded); err != nil {
			return nil, fmt.Errorf("default_view must be one of: list, tree, directory")
		}
		if !validDefaultViews[decoded] {
			return nil, fmt.Errorf("default_view must be one of: list, tree, directory")
		}
		update.DefaultView = &decoded
	}

	if v, ok := raw["default_search_mode"]; ok {
		var decoded string
		if err := json.Unmarshal(v, &decoded); err != nil {
			return nil, fmt.Errorf("default_search_mode must be one of: filename, text")
		}
		if !validDefaultSearchModes[decoded] {
			return nil, fmt.Errorf("default_search_mode must be one of: filename, text")
		}
		update.DefaultSearchMode = &decoded
	}

	if v, ok := raw["max_search_results"]; ok {
		var decoded int
		if err := json.Unmarshal(v, &decoded); err != nil {
			return nil, fmt.Errorf("max_search_results must be one of: 50, 100, 250, 500")
		}
		if !validMaxSearchResults[decoded] {
			return nil, fmt.Errorf("max_search_results must be one of: 50, 100, 250, 500")
		}
		update.MaxSearchResults = &decoded
	}

	return update, nil
}

// settingsUpdateValues flattens the provided fields into key/value pairs for
// persistence. Keys the client did not send are omitted (left unchanged).
func settingsUpdateValues(u *settingsUpdate) map[string]any {
	values := map[string]any{}
	if u.ShowHidden != nil {
		values["show_hidden"] = *u.ShowHidden
	}
	if u.DefaultView != nil {
		values["default_view"] = *u.DefaultView
	}
	if u.DefaultSearchMode != nil {
		values["default_search_mode"] = *u.DefaultSearchMode
	}
	if u.MaxSearchResults != nil {
		values["max_search_results"] = *u.MaxSearchResults
	}
	return values
}
