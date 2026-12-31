// Copyright IBM Corp. 2013, 2026
// SPDX-License-Identifier: MPL-2.0

package qemu

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepSetISO_Run(t *testing.T) {
	dir := t.TempDir()
	isoFile := filepath.Join(dir, "test.qcow2")
	if err := os.WriteFile(isoFile, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	byteServing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
	}))
	defer byteServing.Close()

	noByteServing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer noByteServing.Close()

	testcases := []struct {
		name       string
		url        string
		wantAction multistep.StepAction
		wantPath   string
	}{
		{
			name:       "local path",
			url:        isoFile,
			wantAction: multistep.ActionContinue,
			wantPath:   isoFile,
		},
		{
			name:       "file url",
			url:        "file://" + filepath.ToSlash(isoFile),
			wantAction: multistep.ActionContinue,
			wantPath:   isoFile,
		},
		{
			name:       "missing local file",
			url:        filepath.Join(dir, "missing.qcow2"),
			wantAction: multistep.ActionHalt,
		},
		{
			name:       "local directory",
			url:        dir,
			wantAction: multistep.ActionHalt,
		},
		{
			name:       "http with byte serving",
			url:        byteServing.URL + "/test.iso",
			wantAction: multistep.ActionContinue,
			wantPath:   byteServing.URL + "/test.iso",
		},
		{
			name:       "http without byte serving",
			url:        noByteServing.URL + "/test.iso",
			wantAction: multistep.ActionHalt,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			state := testState(t)
			step := &stepSetISO{
				ResultKey: "iso_path",
				Url:       []string{tc.url},
			}

			if action := step.Run(context.Background(), state); action != tc.wantAction {
				t.Fatalf("bad action: %#v", action)
			}

			if tc.wantAction == multistep.ActionHalt {
				if _, ok := state.GetOk("error"); !ok {
					t.Fatal("should have error")
				}
				return
			}

			if _, ok := state.GetOk("error"); ok {
				t.Fatal("should NOT have error")
			}
			isoPath := state.Get("iso_path").(string)
			if isoPath != tc.wantPath {
				t.Fatalf("bad: iso_path is %s but was supposed to be %s", isoPath, tc.wantPath)
			}
		})
	}
}
