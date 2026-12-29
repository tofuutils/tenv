/*
 *
 * Copyright 2026 tofuutils authors.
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

package uncompress

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestToDir(t *testing.T) {
	t.Parallel()

	acceptAll := func(string) bool { return true }

	t.Run("creates destination and rejects unknown archive kind", func(t *testing.T) {
		t.Parallel()

		dir := filepath.Join(t.TempDir(), "dest")

		err := ToDir(nil, "tool.rar", dir, acceptAll)
		if !errors.Is(err, errArchive) {
			t.Errorf("ToDir() error = %v, want %v", err, errArchive)
		}
		if _, err = os.Stat(dir); err != nil {
			t.Errorf("Stat() error = %v", err)
		}
	})

	// invalid data makes the matching extractor fail with its own error
	for _, fileName := range []string{"tool.tar.gz", "tool.zip"} {
		t.Run("dispatches "+fileName, func(t *testing.T) {
			t.Parallel()

			err := ToDir([]byte("invalid"), fileName, t.TempDir(), acceptAll)
			if err == nil || errors.Is(err, errArchive) {
				t.Errorf("ToDir() error = %v, want extraction error", err)
			}
		})
	}
}
