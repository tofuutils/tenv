/*
 *
 * Copyright 2025 tofuutils authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

package config

import (
	"testing"

	url "github.com/tofuutils/tenv/v4/pkg/github/url"
	terraformurl "github.com/tofuutils/tenv/v4/versionmanager/retriever/terraform/url"
	tofuurl "github.com/tofuutils/tenv/v4/versionmanager/retriever/tofu/url"
)

func TestTofuDefaultRemoteUsesMirrorMode(t *testing.T) {
	t.Parallel()

	// OpenTofu default remote URL: both list and install default to mirror mode
	// (https://get.opentofu.org/tofu/api.json) to avoid GitHub anonymous API rate limits (issue #414).
	conf := RemoteConfig{
		defaultBaseURL: url.Base,
		defaultURL:     tofuurl.Github,
		Data:           map[string]string{},
	}

	if got := conf.GetListMode(); got != ListModeMirror {
		t.Errorf("GetListMode() = %q, want %q", got, ListModeMirror)
	}
	if got := conf.GetInstallMode(); got != ListModeMirror {
		t.Errorf("GetInstallMode() = %q, want %q", got, ListModeMirror)
	}
}

func TestTofuListModeRespectsExplicitOverride(t *testing.T) {
	t.Parallel()

	conf := RemoteConfig{
		defaultBaseURL: url.Base,
		defaultURL:     tofuurl.Github,
		listMode:       ModeAPI,
		Data:           map[string]string{},
	}

	if got := conf.GetListMode(); got != ModeAPI {
		t.Errorf("GetListMode() = %q, want %q", got, ModeAPI)
	}
}

func TestTofuCustomRemoteKeepsDirectInstallMode(t *testing.T) {
	t.Parallel()

	// Custom tofu remote URL: install mode stays direct (existing behaviour).
	conf := RemoteConfig{
		defaultBaseURL: url.Base,
		defaultURL:     tofuurl.Github,
		RemoteURL:      "https://mirror.example.com/tofu",
		Data:           map[string]string{},
	}

	if got := conf.GetInstallMode(); got != InstallModeDirect {
		t.Errorf("GetInstallMode() = %q, want %q", got, InstallModeDirect)
	}
}

func TestOtherToolsDefaultsUnchanged(t *testing.T) {
	t.Parallel()

	// Terraform default remote: list and install default to api (unchanged).
	conf := RemoteConfig{
		defaultBaseURL: terraformurl.Hashicorp,
		defaultURL:     terraformurl.Hashicorp,
		Data:           map[string]string{},
	}

	if got := conf.GetListMode(); got != ModeAPI {
		t.Errorf("GetListMode() = %q, want %q", got, ModeAPI)
	}
	if got := conf.GetInstallMode(); got != ModeAPI {
		t.Errorf("GetInstallMode() = %q, want %q", got, ModeAPI)
	}
}
