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

package targz

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

type entry struct {
	name     string
	content  string
	typeflag byte
}

func buildTarGz(t *testing.T, entries ...entry) []byte {
	t.Helper()

	var buf bytes.Buffer
	gzipWriter := gzip.NewWriter(&buf)
	tarWriter := tar.NewWriter(gzipWriter)
	for _, item := range entries {
		header := &tar.Header{Name: item.name, Typeflag: item.typeflag, Mode: 0o755, Size: int64(len(item.content))}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatalf("WriteHeader(%q) error = %v", item.name, err)
		}
		if _, err := tarWriter.Write([]byte(item.content)); err != nil {
			t.Fatalf("Write(%q) error = %v", item.name, err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatalf("tar Close() error = %v", err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatalf("gzip Close() error = %v", err)
	}

	return buf.Bytes()
}

func acceptAll(string) bool { return true }

func TestUntarToDir(t *testing.T) {
	t.Parallel()

	t.Run("extracts directories and nested files", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		data := buildTarGz(t,
			entry{name: "sub/", typeflag: tar.TypeDir},
			entry{name: "sub/a.txt", content: "a", typeflag: tar.TypeReg},
		)

		if err := UntarToDir(data, dir, acceptAll); err != nil {
			t.Fatalf("UntarToDir() error = %v", err)
		}

		got, err := os.ReadFile(filepath.Join(dir, "sub", "a.txt"))
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		if string(got) != "a" {
			t.Errorf("content = %q, want %q", got, "a")
		}
	})

	t.Run("skips entries rejected by filter", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		data := buildTarGz(t, entry{name: "LICENSE", content: "text", typeflag: tar.TypeReg})

		if err := UntarToDir(data, dir, func(string) bool { return false }); err != nil {
			t.Fatalf("UntarToDir() error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "LICENSE")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("LICENSE should not be extracted, Stat() error = %v", err)
		}
	})

	t.Run("rejects path traversal", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		data := buildTarGz(t, entry{name: "../evil.txt", content: "x", typeflag: tar.TypeReg})

		if err := UntarToDir(data, filepath.Join(root, "dest"), acceptAll); err == nil {
			t.Error("UntarToDir() error = nil, want error")
		}
		if _, err := os.Stat(filepath.Join(root, "evil.txt")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("file written outside destination, Stat() error = %v", err)
		}
	})

	t.Run("fails on unsupported entry type", func(t *testing.T) {
		t.Parallel()

		data := buildTarGz(t, entry{name: "pipe", typeflag: tar.TypeFifo})

		if err := UntarToDir(data, t.TempDir(), acceptAll); err == nil {
			t.Error("UntarToDir() error = nil, want error")
		}
	})

	t.Run("fails on invalid archive", func(t *testing.T) {
		t.Parallel()

		if err := UntarToDir([]byte("not a gzip"), t.TempDir(), acceptAll); err == nil {
			t.Error("UntarToDir() error = nil, want error")
		}
	})
}
