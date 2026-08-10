package api

import (
	"net/http"

	"github.com/wtasg/os-browser/src/server/network"
)

// nonNil returns an empty slice instead of nil so list endpoints always
// marshal `[]` rather than `null` — the client models every collection as an
// array and renders "empty subsystem" states from it.
func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func (s *Server) handleNetworkInterfaces(w http.ResponseWriter, r *http.Request) {
	if s.network == nil {
		writeJSON(w, http.StatusOK, []network.NetworkInterface{})
		return
	}
	items, err := s.network.Interfaces(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, nonNil(items))
}

func (s *Server) handleNetworkConnections(w http.ResponseWriter, r *http.Request) {
	if s.network == nil {
		writeJSON(w, http.StatusOK, []network.NetworkConnection{})
		return
	}
	items, err := s.network.Connections(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, nonNil(items))
}

func (s *Server) handleNetworkBluetooth(w http.ResponseWriter, r *http.Request) {
	if s.network == nil {
		writeJSON(w, http.StatusOK, []network.BluetoothDevice{})
		return
	}
	items, err := s.network.Bluetooth(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, nonNil(items))
}

func (s *Server) handleNetworkUSB(w http.ResponseWriter, r *http.Request) {
	if s.network == nil {
		writeJSON(w, http.StatusOK, []network.USBDevice{})
		return
	}
	items, err := s.network.USB(r.Context())
	if err != nil {
		writeError(w, "", err)
		return
	}
	writeJSON(w, http.StatusOK, nonNil(items))
}
