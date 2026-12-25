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

package limitedcopy

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

func TestFilterEOF(t *testing.T) {
	t.Parallel()

	otherErr := errors.New("boom")

	tests := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"nil error", nil, nil},
		{"EOF is filtered", io.EOF, nil},
		{"wrapped EOF is filtered", fmt.Errorf("read failed: %w", io.EOF), nil},
		{"other error is kept", otherErr, otherErr},
		{"unexpected EOF is kept", io.ErrUnexpectedEOF, io.ErrUnexpectedEOF},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := FilterEOF(testCase.err)
			if !errors.Is(got, testCase.wantErr) {
				t.Errorf("FilterEOF() = %v, want %v", got, testCase.wantErr)
			}
		})
	}
}

func TestCopy(t *testing.T) {
	t.Parallel()

	t.Run("copies content", func(t *testing.T) {
		t.Parallel()

		dest := filepath.Join(t.TempDir(), "out.txt")

		if err := Copy(dest, strings.NewReader("hello tenv"), 0o644); err != nil {
			t.Fatalf("Copy() error = %v", err)
		}

		got, err := os.ReadFile(dest)
		if err != nil {
			t.Fatalf("ReadFile() error = %v", err)
		}
		if string(got) != "hello tenv" {
			t.Errorf("file content = %q, want %q", got, "hello tenv")
		}
	})

	t.Run("empty reader creates empty file", func(t *testing.T) {
		t.Parallel()

		dest := filepath.Join(t.TempDir(), "empty.txt")

		if err := Copy(dest, strings.NewReader(""), 0o644); err != nil {
			t.Fatalf("Copy() error = %v", err)
		}

		info, err := os.Stat(dest)
		if err != nil {
			t.Fatalf("Stat() error = %v", err)
		}
		if info.Size() != 0 {
			t.Errorf("file size = %d, want 0", info.Size())
		}
	})

	t.Run("fails if destination already exists", func(t *testing.T) {
		t.Parallel()

		dest := filepath.Join(t.TempDir(), "out.txt")
		if err := os.WriteFile(dest, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}

		err := Copy(dest, strings.NewReader("new"), 0o644)
		if !errors.Is(err, fs.ErrExist) {
			t.Errorf("Copy() error = %v, want %v", err, fs.ErrExist)
		}

		got, _ := os.ReadFile(dest)
		if string(got) != "old" {
			t.Errorf("existing file was changed: %q", got)
		}
	})

	t.Run("fails if parent directory is missing", func(t *testing.T) {
		t.Parallel()

		dest := filepath.Join(t.TempDir(), "missing", "out.txt")

		err := Copy(dest, strings.NewReader("data"), 0o644)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Copy() error = %v, want %v", err, fs.ErrNotExist)
		}
	})

	t.Run("returns reader error", func(t *testing.T) {
		t.Parallel()

		dest := filepath.Join(t.TempDir(), "out.txt")
		wantErr := errors.New("read failed")

		err := Copy(dest, errReader{err: wantErr}, 0o644)
		if !errors.Is(err, wantErr) {
			t.Errorf("Copy() error = %v, want %v", err, wantErr)
		}
	})
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}

	return len(p), nil
}

func TestCopyTooBig(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("skipping: writes 200MB to a temp file")
	}

	dest := filepath.Join(t.TempDir(), "big.bin")

	err := Copy(dest, zeroReader{}, 0o644)
	if !errors.Is(err, errFileTooBig) {
		t.Errorf("Copy() error = %v, want %v", err, errFileTooBig)
	}
}
