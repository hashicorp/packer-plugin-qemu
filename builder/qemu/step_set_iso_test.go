// SPDX-License-Identifier: MPL-2.0

package qemu

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepSetISOMirrorOrder(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		primaryStatus         int
		primarySupportsRanges bool
		wantPath              string
		wantRequests          []string
	}{
		{
			name:                  "both mirrors eligible",
			primaryStatus:         http.StatusOK,
			primarySupportsRanges: true,
			wantPath:              "/primary.iso",
			wantRequests:          []string{"HEAD /primary.iso"},
		},
		{
			name:                  "primary unavailable",
			primaryStatus:         http.StatusServiceUnavailable,
			primarySupportsRanges: true,
			wantPath:              "/fallback.iso",
			wantRequests:          []string{"HEAD /primary.iso", "HEAD /fallback.iso"},
		},
		{
			name:          "primary lacks byte ranges",
			primaryStatus: http.StatusOK,
			wantPath:      "/fallback.iso",
			wantRequests:  []string{"HEAD /primary.iso", "HEAD /fallback.iso"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var requests []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				requests = append(requests, r.Method+" "+r.URL.Path)
				mu.Unlock()
				if r.URL.Path == "/primary.iso" {
					if tc.primarySupportsRanges {
						w.Header().Set("Accept-Ranges", "bytes")
					}
					w.WriteHeader(tc.primaryStatus)
					return
				}
				w.Header().Set("Accept-Ranges", "bytes")
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			state := testState(t)
			step := &stepSetISO{
				ResultKey: "iso_path",
				Url:       []string{server.URL + "/primary.iso", server.URL + "/fallback.iso"},
			}
			if step.Run(context.Background(), state) != multistep.ActionContinue {
				t.Fatalf("ISO selection halted: %v", state.Get("error"))
			}
			if got, want := state.Get("iso_path"), server.URL+tc.wantPath; got != want {
				t.Errorf("selected URL = %q, want %q", got, want)
			}
			mu.Lock()
			defer mu.Unlock()
			if !slices.Equal(requests, tc.wantRequests) {
				t.Errorf("requests = %v, want %v", requests, tc.wantRequests)
			}
		})
	}
}
