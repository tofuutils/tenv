/*
 *
 * Copyright 2024 tofuutils authors.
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

package tomlparser_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hashicorp/go-hclog"

	"github.com/tofuutils/tenv/v4/config"
	"github.com/tofuutils/tenv/v4/pkg/loghelper"
	tomlparser "github.com/tofuutils/tenv/v4/versionmanager/semantic/parser/toml"
)

func TestRetrieveVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data string
		want string
	}{
		{name: "Present", data: `version = "0.69.1"`, want: "0.69.1"},
		{name: "Constraint", data: `version = ">= 0.69, < 1.0"`, want: ">= 0.69, < 1.0"},
		{name: "OtherKeys", data: "# tgswitch configuration\nbin = \"/usr/local/bin/terragrunt\"\nversion = \"0.69.1\"\n", want: "0.69.1"},
		{name: "MissingKey", data: `bin = "/usr/local/bin/terragrunt"`},
		{name: "EmptyVersion", data: `version = ""`},
		{name: "EmptyFile"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			filePath := writeFile(t, test.data)
			conf, displayed := makeConf()

			got, err := tomlparser.RetrieveVersion(filePath, conf)
			if err != nil {
				t.Fatalf("RetrieveVersion(%q) unexpected error : %v", test.data, err)
			}
			if got != test.want {
				t.Errorf("RetrieveVersion(%q) = %q, want %q", test.data, got, test.want)
			}

			var wantDisplayed []string
			if test.want != "" {
				wantDisplayed = []string{"Resolved version from " + filePath + " : " + test.want}
			}
			if !slices.Equal(*displayed, wantDisplayed) {
				t.Errorf("RetrieveVersion(%q) displayed %q, want %q", test.data, *displayed, wantDisplayed)
			}
		})
	}
}

func TestRetrieveVersionInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data string
	}{
		{name: "Syntax", data: `version = "0.69.1`},
		{name: "NotString", data: `version = 0.69`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			conf, _ := makeConf()
			if got, err := tomlparser.RetrieveVersion(writeFile(t, test.data), conf); err == nil {
				t.Errorf("RetrieveVersion(%q) = %q, want an error", test.data, got)
			}
		})
	}
}

func TestRetrieveVersionMissingFile(t *testing.T) {
	t.Parallel()

	conf, displayed := makeConf()
	got, err := tomlparser.RetrieveVersion(filepath.Join(t.TempDir(), ".tgswitch.toml"), conf)
	if err != nil {
		t.Fatal("Missing file should be ignored, get :", err)
	}
	if got != "" || len(*displayed) != 0 {
		t.Errorf("RetrieveVersion on missing file = %q (displayed %q), want no version", got, *displayed)
	}
}

// makeConf returns a configuration with the messages displayed to the user while using it.
func makeConf() (*config.Config, *[]string) {
	var displayed []string
	display := func(msg string) {
		displayed = append(displayed, msg)
	}

	return &config.Config{Displayer: loghelper.MakeBasicDisplayer(hclog.NewNullLogger(), display)}, &displayed
}

func writeFile(t *testing.T, data string) string {
	t.Helper()

	filePath := filepath.Join(t.TempDir(), ".tgswitch.toml")
	if err := os.WriteFile(filePath, []byte(data), 0o600); err != nil {
		t.Fatal("Unexpected write error :", err)
	}

	return filePath
}
