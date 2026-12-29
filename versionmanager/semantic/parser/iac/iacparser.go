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

package iacparser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"

	"github.com/tofuutils/tenv/v4/config"
	"github.com/tofuutils/tenv/v4/config/cmdconst"
	"github.com/tofuutils/tenv/v4/pkg/loghelper"
)

const (
	jsonExt             = ".json"
	requiredVersionName = "required_version"
)

type similarKey struct {
	name string
	json bool
}

type ExtDescription struct {
	Value  string
	Parser func(string) (*hcl.File, hcl.Diagnostics)
}

var terraformPartialSchema = &hcl.BodySchema{ //nolint
	Blocks: []hcl.BlockHeaderSchema{{Type: cmdconst.TerraformName}},
}

var versionPartialSchema = &hcl.BodySchema{ //nolint
	Attributes: []hcl.AttributeSchema{{Name: requiredVersionName}},
}

func GatherRequiredVersion(conf *config.Config, exts []ExtDescription) ([]string, error) {
	if len(exts) == 0 {
		return nil, nil
	}

	conf.Displayer.Display("Scan project to find IAC files")

	var foundFiles []string //nolint
	if conf.Displayer.IsDebug() {
		defer func() {
			if len(foundFiles) == 0 {
				conf.Displayer.Log(hclog.Debug, "No IAC files found")
			} else {
				conf.Displayer.Log(hclog.Debug, "Read", "filePaths", foundFiles)
			}
		}()
	}

	entries, err := os.ReadDir(conf.WorkPath)
	if err != nil {
		return nil, err
	}

	// files sharing a base name only shadow each other within the same syntax :
	// foo.tofu hides foo.tf and foo.tofu.json hides foo.tf.json, but foo.tf and foo.tf.json are both read.
	similar := map[similarKey]int{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}

		for index, extDesc := range exts {
			if cleanedName, found := strings.CutSuffix(name, extDesc.Value); found {
				extFlag := 1 << index
				key := similarKey{name: cleanedName, json: strings.HasSuffix(extDesc.Value, jsonExt)}
				similar[key] |= extFlag

				break
			}
		}
	}

	var requiredVersions []string
	var parsedFile *hcl.File
	var diags hcl.Diagnostics
	foundFiles = make([]string, 0, len(similar))
	for key, fileExts := range similar {
		ext := filterExts(fileExts, exts)
		name := key.name + ext.Value
		foundFiles = append(foundFiles, name)

		parsedFile, diags = ext.Parser(filepath.Join(conf.WorkPath, name))
		if diags.HasErrors() {
			return nil, diags
		}
		if parsedFile == nil {
			continue
		}

		extracted := extractRequiredVersion(parsedFile.Body, conf)
		requiredVersions = append(requiredVersions, extracted...)
	}

	return requiredVersions, nil
}

func extractRequiredVersion(body hcl.Body, conf *config.Config) []string {
	rootContent, _, diags := body.PartialContent(terraformPartialSchema)
	if diags.HasErrors() {
		conf.Displayer.Log(hclog.Warn, "Failed to parse hcl file", loghelper.Error, diags)

		return nil
	}

	requiredVersions := make([]string, 0, 1)
	for _, block := range rootContent.Blocks {
		content, _, diags := block.Body.PartialContent(versionPartialSchema)
		if diags.HasErrors() {
			conf.Displayer.Log(hclog.Warn, "Failed to parse hcl block", loghelper.Error, diags)

			return nil
		}

		attr, exists := content.Attributes[requiredVersionName]
		if !exists {
			continue
		}

		val, diags := attr.Expr.Value(nil)
		if diags.HasErrors() {
			conf.Displayer.Log(hclog.Warn, "Failed to parse hcl attribute", loghelper.Error, diags)

			return nil
		}

		val, err := convert.Convert(val, cty.String)
		if err != nil {
			conf.Displayer.Log(hclog.Warn, "Failed to convert hcl attribute", loghelper.Error, err)

			return nil
		}

		if val.IsNull() {
			conf.Displayer.Log(hclog.Debug, "Empty hcl attribute")

			continue
		}

		if !val.IsWhollyKnown() {
			conf.Displayer.Log(hclog.Warn, "Unknown hcl attribute")

			continue
		}
		requiredVersions = append(requiredVersions, val.AsString())
	}

	return requiredVersions
}

func filterExts(fileExts int, exts []ExtDescription) ExtDescription {
	for index, ext := range exts { // has a meaningful order
		extFlag := 1 << index
		if fileExts&extFlag != 0 {
			return ext
		}
	}

	return ExtDescription{} // unreachable (fileExts should have at least one value from exts)
}
