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

package zip

import (
	"archive/zip"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

type entry struct {
	name    string
	content string
}

// buildZip creates an in-memory archive, a name ending with "/" is a directory.
func buildZip(t *testing.T, entries ...entry) []byte {
	t.Helper()

	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	for _, item := range entries {
		file, err := writer.Create(item.name)
		if err != nil {
			t.Fatalf("Create(%q) error = %v", item.name, err)
		}
		if _, err = file.Write([]byte(item.content)); err != nil {
			t.Fatalf("Write(%q) error = %v", item.name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	return buf.Bytes()
}

func acceptAll(string) bool { return true }

func assertContent(t *testing.T, path string, want string) {
	t.Helper()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != want {
		t.Errorf("content of %s = %q, want %q", path, got, want)
	}
}

func TestUnzipToDir(t *testing.T) {
	t.Parallel()

	t.Run("extracts directory entries and nested files", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		data := buildZip(t, entry{name: "sub/"}, entry{name: "sub/a.txt", content: "a"})

		if err := UnzipToDir(data, dir, acceptAll); err != nil {
			t.Fatalf("UnzipToDir() error = %v", err)
		}

		assertContent(t, filepath.Join(dir, "sub", "a.txt"), "a")
	})

	t.Run("extracts only entries accepted by filter", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		data := buildZip(t, entry{name: "docs/"}, entry{name: "tool", content: "bin"}, entry{name: "LICENSE", content: "text"})
		onlyTool := func(path string) bool { return filepath.Base(path) == "tool" }

		if err := UnzipToDir(data, dir, onlyTool); err != nil {
			t.Fatalf("UnzipToDir() error = %v", err)
		}

		assertContent(t, filepath.Join(dir, "tool"), "bin")
		for _, name := range []string{"LICENSE", "docs"} {
			if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s should not be extracted, Stat() error = %v", name, err)
			}
		}
	})

	t.Run("rejects path traversal", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		data := buildZip(t, entry{name: "../evil.txt", content: "x"})

		if err := UnzipToDir(data, filepath.Join(root, "dest"), acceptAll); err == nil {
			t.Error("UnzipToDir() error = nil, want error")
		}
		if _, err := os.Stat(filepath.Join(root, "evil.txt")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("file written outside destination, Stat() error = %v", err)
		}
	})

	t.Run("fails on invalid archive", func(t *testing.T) {
		t.Parallel()

		if err := UnzipToDir([]byte("not a zip"), t.TempDir(), acceptAll); err == nil {
			t.Error("UnzipToDir() error = nil, want error")
		}
	})
}
