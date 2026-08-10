package api

import (
	"net/http"

	"github.com/wtasg/os-browser/src/server/network"
)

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
	writeJSON(w, http.StatusOK, items)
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
	writeJSON(w, http.StatusOK, items)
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
	writeJSON(w, http.StatusOK, items)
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
	writeJSON(w, http.StatusOK, items)
}
