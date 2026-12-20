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

package tofudlmirroring

import (
	"errors"
	"testing"

	"github.com/tofuutils/tenv/v4/pkg/apimsg"
)

func TestExtractReleases(t *testing.T) {
	t.Parallel()

	value := map[string]any{
		"versions": []any{
			map[string]any{"id": "1.9.1"},
			map[string]any{"id": "1.9.0"},
		},
	}

	releases, err := ExtractReleases(value)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(releases) != 2 {
		t.Fatalf("Unexpected number of releases: %d", len(releases))
	}
	if releases[0] != "1.9.1" || releases[1] != "1.9.0" {
		t.Errorf("Unexpected releases: %v", releases)
	}
}

func TestExtractReleasesMissingVersions(t *testing.T) {
	t.Parallel()

	if _, err := ExtractReleases(map[string]any{"not_versions": []any{}}); !errors.Is(err, apimsg.ErrReturn) {
		t.Errorf("Expected ErrReturn for missing versions, got %v", err)
	}
}

func TestExtractReleasesVersionWithoutID(t *testing.T) {
	t.Parallel()

	if _, err := ExtractReleases(map[string]any{"versions": []any{map[string]any{}}}); !errors.Is(err, apimsg.ErrReturn) {
		t.Errorf("Expected ErrReturn for version without id, got %v", err)
	}
}
