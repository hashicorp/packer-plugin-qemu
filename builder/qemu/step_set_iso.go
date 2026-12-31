// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package qemu

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	urlhelper "github.com/hashicorp/go-getter/v2/helper/url"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/net"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

// This step set iso_patch to available url
type stepSetISO struct {
	ResultKey string
	Url       []string
}

func (s *stepSetISO) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packersdk.Ui)

	iso_path := ""

	for _, url := range s.Url {
		if path, ok := localISOPath(url); ok {
			iso_path = path
			continue
		}

		req, err := http.NewRequest("HEAD", url, nil)
		if err != nil {
			continue
		}

		req.Header.Set("User-Agent", "Packer")

		httpClient := net.HttpClientWithEnvironmentProxy()

		res, err := httpClient.Do(req)
		if err == nil && (res.StatusCode >= 200 && res.StatusCode < 300) {
			if res.Header.Get("Accept-Ranges") == "bytes" {
				iso_path = url
			}
		}
	}

	if iso_path == "" {
		err := fmt.Errorf("No usable ISO found. Local files must exist and the HTTP server must support Accept-Ranges=bytes")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(s.ResultKey, iso_path)

	return multistep.ActionContinue
}

func (s *stepSetISO) Cleanup(state multistep.StateBag) {}

// localISOPath returns the absolute path of url when it is a plain path or
// file:// URL pointing to an existing local file.
func localISOPath(url string) (string, bool) {
	u, err := urlhelper.Parse(url)
	if err != nil || (u.Scheme != "" && u.Scheme != "file") {
		return "", false
	}
	path, err := filepath.Abs(filepath.FromSlash(u.Path))
	if err != nil {
		return "", false
	}
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		return "", false
	}
	return path, true
}
