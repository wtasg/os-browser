package network

import "context"

type Provider interface {
	Interfaces(ctx context.Context) ([]NetworkInterface, error)
	Connections(ctx context.Context) ([]NetworkConnection, error)
	Bluetooth(ctx context.Context) ([]BluetoothDevice, error)
	USB(ctx context.Context) ([]USBDevice, error)
}

type NetworkInterface struct {
	Name            string   `json:"name"`
	HardwareAddress string   `json:"mac"`
	IPv4            []string `json:"ipv4"`
	IPv6            []string `json:"ipv6"`
	Up              bool     `json:"up"`
	Type            string   `json:"type"`
	Wireless        bool     `json:"wireless"`
	SSID            string   `json:"ssid"`
	Connected       bool     `json:"connected"`
	Signal          int      `json:"signal_dbm"`
	SignalAvailable bool     `json:"signal_available"`
}

type NetworkConnection struct {
	Type    string `json:"type"`
	Address string `json:"address"`
	Status  string `json:"status"`
	Peer    string `json:"peer"`
}

type BluetoothDevice struct {
	Adapter   string `json:"adapter"`
	Name      string `json:"name"`
	Address   string `json:"address"`
	Connected bool   `json:"connected"`
}

type USBDevice struct {
	Bus    string `json:"bus"`
	Device string `json:"device"`
	Name   string `json:"name"`
	Vendor string `json:"vendor"`
}
