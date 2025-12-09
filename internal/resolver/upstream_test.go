package resolver

import (
	"testing"
	"time"

	"github.com/moinuddin14/kokdns/internal/logging"
)

func TestNewUpstream(t *testing.T) {
	logger := logging.New(logging.Options{Level: "error", Format: "text"})

	tests := []struct {
		name    string
		servers []string
		wantErr bool
	}{
		{
			name:    "valid servers",
			servers: []string{"8.8.8.8:53", "1.1.1.1:53"},
			wantErr: false,
		},
		{
			name:    "single server",
			servers: []string{"8.8.8.8:53"},
			wantErr: false,
		},
		{
			name:    "empty servers",
			servers: []string{},
			wantErr: true,
		},
		{
			name:    "nil servers",
			servers: nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := NewUpstream(tt.servers, 5*time.Second, logger)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewUpstream() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && u == nil {
				t.Error("expected non-nil upstream")
			}
		})
	}
}

func TestUpstreamServers(t *testing.T) {
	logger := logging.New(logging.Options{Level: "error", Format: "text"})
	servers := []string{"8.8.8.8:53", "1.1.1.1:53"}

	u, err := NewUpstream(servers, 5*time.Second, logger)
	if err != nil {
		t.Fatalf("NewUpstream() error = %v", err)
	}

	got := u.Servers()
	if len(got) != len(servers) {
		t.Errorf("Servers() returned %d servers, want %d", len(got), len(servers))
	}

	for i, s := range got {
		if s != servers[i] {
			t.Errorf("Servers()[%d] = %s, want %s", i, s, servers[i])
		}
	}
}

func TestErrNoUpstreams(t *testing.T) {
	if ErrNoUpstreams.Error() != "no upstream servers configured" {
		t.Errorf("unexpected error message: %s", ErrNoUpstreams.Error())
	}
}

func TestErrAllUpstreamsFailed(t *testing.T) {
	if ErrAllUpstreamsFailed.Error() != "all upstream servers failed" {
		t.Errorf("unexpected error message: %s", ErrAllUpstreamsFailed.Error())
	}
}
