package main

import (
	"reflect"
	"testing"

	"github.com/wtasg/os-browser/src/server/config"
)

func TestClientOrigins(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.Client
		want []string
	}{
		{
			name: "loopback host gets localhost mirror",
			cfg:  config.Client{Host: "127.0.0.1", Port: 25002},
			want: []string{"http://127.0.0.1:25002", "http://localhost:25002"},
		},
		{
			name: "custom host kept as-is",
			cfg:  config.Client{Host: "10.0.0.5", Port: 3000},
			want: []string{"http://10.0.0.5:3000"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := clientOrigins(tc.cfg); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("clientOrigins(%+v) = %v, want %v", tc.cfg, got, tc.want)
			}
		})
	}
}
