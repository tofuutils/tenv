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

package terragruntparser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/hcl/v2/hclparse"

	"github.com/tofuutils/tenv/v4/config"
	"github.com/tofuutils/tenv/v4/pkg/loghelper"
	terragruntparser "github.com/tofuutils/tenv/v4/versionmanager/semantic/parser/terragrunt"
)

const (
	hclData = `
terraform_version_constraint  = ">= 1.5.0"
terragrunt_version_constraint = "~> 0.69"

terraform {
  source = "./module"
}

locals {
  name = "test"
}
`

	jsonData = `{
  "terraform_version_constraint": ">= 1.5.0",
  "terragrunt_version_constraint": "~> 0.69",
  "locals": {"name": "test"}
}`
)

var (
	terraformHCL   = terragruntparser.TerragruntParser.RetrieveTerraformVersionConstraintFromHCL   //nolint
	terraformJSON  = terragruntparser.TerragruntParser.RetrieveTerraformVersionConstraintFromJSON  //nolint
	terragruntHCL  = terragruntparser.TerragruntParser.RetrieveTerragruntVersionConstraintFromHCL  //nolint
	terragruntJSON = terragruntparser.TerragruntParser.RetrieveTerragruntVersionConstraintFromJSON //nolint
)

type retrieveFunc = func(terragruntparser.TerragruntParser, string, *config.Config) (string, error)

func TestRetrieveVersionConstraint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fileName string
		data     string
		retrieve retrieveFunc
		want     string
	}{
		{name: "TerraformHCL", fileName: terragruntparser.HCLName, data: hclData, retrieve: terraformHCL, want: ">= 1.5.0"},
		{name: "TerraformJSON", fileName: terragruntparser.JSONName, data: jsonData, retrieve: terraformJSON, want: ">= 1.5.0"},
		{name: "TerragruntHCL", fileName: terragruntparser.HCLName, data: hclData, retrieve: terragruntHCL, want: "~> 0.69"},
		{name: "TerragruntJSON", fileName: terragruntparser.JSONName, data: jsonData, retrieve: terragruntJSON, want: "~> 0.69"},
		{name: "NumberHCL", fileName: terragruntparser.HCLName, data: `terragrunt_version_constraint = 0.69`, retrieve: terragruntHCL, want: "0.69"},
		{name: "NumberJSON", fileName: terragruntparser.JSONName, data: `{"terragrunt_version_constraint": 0.69}`, retrieve: terragruntJSON, want: "0.69"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := retrieveFromData(t, test.fileName, test.data, test.retrieve)
			if err != nil {
				t.Fatal("Unexpected error :", err)
			}
			if got != test.want {
				t.Errorf("Unexpected constraint : got %q, want %q", got, test.want)
			}
		})
	}
}

// Files without a usable constraint must be ignored, to let tenv continue its search.
func TestRetrieveVersionConstraintIgnored(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fileName string
		data     string
		retrieve retrieveFunc
	}{
		{name: "EmptyHCL", fileName: terragruntparser.HCLName, retrieve: terragruntHCL},
		{name: "EmptyJSON", fileName: terragruntparser.JSONName, data: `{}`, retrieve: terragruntJSON},
		{name: "OnlyTerraform", fileName: terragruntparser.HCLName, data: `terraform_version_constraint = ">= 1.5.0"`, retrieve: terragruntHCL},
		{name: "OnlyTerragrunt", fileName: terragruntparser.HCLName, data: `terragrunt_version_constraint = "~> 0.69"`, retrieve: terraformHCL},
		{name: "Block", fileName: terragruntparser.HCLName, data: "terragrunt_version_constraint {\n}\n", retrieve: terragruntHCL},
		{name: "FunctionCall", fileName: terragruntparser.HCLName, data: `terragrunt_version_constraint = get_env("TG_VERSION")`, retrieve: terragruntHCL},
		{name: "Local", fileName: terragruntparser.HCLName, data: `terragrunt_version_constraint = local.version`, retrieve: terragruntHCL},
		{name: "List", fileName: terragruntparser.HCLName, data: `terragrunt_version_constraint = ["~> 0.69"]`, retrieve: terragruntHCL},
		{name: "NullHCL", fileName: terragruntparser.HCLName, data: `terragrunt_version_constraint = null`, retrieve: terragruntHCL},
		{name: "NullJSON", fileName: terragruntparser.JSONName, data: `{"terragrunt_version_constraint": null}`, retrieve: terragruntJSON},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := retrieveFromData(t, test.fileName, test.data, test.retrieve)
			if err != nil {
				t.Fatal("Unexpected error :", err)
			}
			if got != "" {
				t.Errorf("Unexpected constraint : got %q, want none", got)
			}
		})
	}
}

func TestRetrieveVersionConstraintInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fileName string
		data     string
		retrieve retrieveFunc
	}{
		{name: "HCL", fileName: terragruntparser.HCLName, data: `terragrunt_version_constraint = `, retrieve: terragruntHCL},
		{name: "JSON", fileName: terragruntparser.JSONName, data: `{"terragrunt_version_constraint": `, retrieve: terragruntJSON},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got, err := retrieveFromData(t, test.fileName, test.data, test.retrieve); err == nil {
				t.Errorf("Should fail on invalid syntax, get : %q", got)
			}
		})
	}
}

func TestRetrieveVersionConstraintMissingFile(t *testing.T) {
	t.Parallel()

	parser := terragruntparser.Make(hclparse.NewParser())
	conf := &config.Config{Displayer: loghelper.InertDisplayer}

	got, err := parser.RetrieveTerragruntVersionConstraintFromHCL(filepath.Join(t.TempDir(), terragruntparser.HCLName), conf)
	if err != nil {
		t.Fatal("Missing file should be ignored, get :", err)
	}
	if got != "" {
		t.Errorf("Unexpected constraint : got %q, want none", got)
	}
}

func retrieveFromData(t *testing.T, fileName string, data string, retrieve retrieveFunc) (string, error) {
	t.Helper()

	filePath := filepath.Join(t.TempDir(), fileName)
	if err := os.WriteFile(filePath, []byte(data), 0o600); err != nil {
		t.Fatal("Unexpected write error :", err)
	}

	parser := terragruntparser.Make(hclparse.NewParser())

	return retrieve(parser, filePath, &config.Config{Displayer: loghelper.InertDisplayer})
}
