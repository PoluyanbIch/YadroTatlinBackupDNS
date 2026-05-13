package dns

import (
	"os"
	"testing"
)

func TestDNSManagerAdd(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "resolv.conf")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tests := []struct {
		name    string
		ip      string
		wantErr bool
	}{
		{name: "valid ip", ip: "8.8.8.8", wantErr: false},
		{name: "invalid ip", ip: "invalid_ip", wantErr: true},
		{name: "valid ip cloudflare", ip: "1.1.1.1", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewManager(tmpFile.Name())
			err := m.Add(tt.ip)
			if (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDNSManagerList(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "resolv.conf")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tests := []struct {
		name    string
		addIPs  []string
		want    []string
		wantErr bool
	}{
		{name: "empty list", addIPs: []string{}, want: []string{}, wantErr: false},
		{name: "single ip", addIPs: []string{"8.8.8.8"}, want: []string{"8.8.8.8"}, wantErr: false},
		{name: "multiple ips", addIPs: []string{"8.8.8.8", "1.1.1.1"}, want: []string{"8.8.8.8", "1.1.1.1"}, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewManager(tmpFile.Name())
			for _, ip := range tt.addIPs {
				m.Add(ip)
			}

			got, err := m.List()
			if (err != nil) != tt.wantErr {
				t.Errorf("List() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if len(got) != len(tt.want) {
				t.Errorf("List() got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDNSManagerRemove(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "resolv.conf")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tests := []struct {
		name     string
		addIP    string
		removeIP string
		wantErr  bool
	}{
		{name: "remove existing ip", addIP: "8.8.8.8", removeIP: "8.8.8.8", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewManager(tmpFile.Name())
			m.Add(tt.addIP)
			err := m.Remove(tt.removeIP)
			if (err != nil) != tt.wantErr {
				t.Errorf("Remove() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			list, _ := m.List()
			if len(list) != 0 {
				t.Errorf("After remove, expected empty list, got %v", list)
			}
		})
	}
}
