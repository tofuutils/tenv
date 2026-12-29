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

package versionmanager_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/tofuutils/tenv/v4/config"
	"github.com/tofuutils/tenv/v4/pkg/loghelper"
	"github.com/tofuutils/tenv/v4/versionmanager"
)

func newTestVersionManager(t *testing.T) (versionmanager.VersionManager, string) {
	t.Helper()

	rootPath := t.TempDir()
	conf := &config.Config{
		Displayer: loghelper.InertDisplayer,
		LockPath:  t.TempDir(),
		RootPath:  rootPath,
	}

	return versionmanager.Make(conf, "TOFU", "OpenTofu", nil, nil, nil), rootPath
}

func TestUninstallMultipleRejectsPathTraversalAndInvalidVersions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		version string
	}{
		{name: "empty", version: ""},
		{name: "dot", version: "."},
		{name: "dotdot", version: ".."},
		{name: "parent traversal", version: "../Terraform"},
		{name: "nested traversal", version: "1.8.0/../../Terraform"},
		{name: "windows backslash traversal", version: `..\Terraform`},
		{name: "non-version string", version: "not-a-version"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			manager, rootPath := newTestVersionManager(t)
			siblingDir := filepath.Join(rootPath, "Terraform", "1.9.0")
			if err := os.MkdirAll(siblingDir, 0o755); err != nil {
				t.Fatalf("failed to create sibling directory: %v", err)
			}

			if err := manager.UninstallMultiple([]string{testCase.version}); err == nil {
				t.Fatalf("expected error for version %q, got nil", testCase.version)
			}

			if _, err := os.Stat(siblingDir); err != nil {
				t.Fatalf("sibling directory should still exist after rejected uninstall of %q: %v", testCase.version, err)
			}
		})
	}
}

func TestUninstallMultipleValidAndCleanedVersions(t *testing.T) {
	t.Parallel()

	manager, rootPath := newTestVersionManager(t)
	v1Dir := filepath.Join(rootPath, "OpenTofu", "1.8.0")
	v2Dir := filepath.Join(rootPath, "OpenTofu", "1.9.0")
	for _, dir := range []string{v1Dir, v2Dir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("failed to create version directory %s: %v", dir, err)
		}
	}

	if err := manager.UninstallMultiple([]string{"v1.8.0", "1.9.0"}); err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}

	for _, dir := range []string{v1Dir, v2Dir} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be removed, stat err: %v", dir, err)
		}
	}
}

func TestUninstallMultiplePropagatesRemoveError(t *testing.T) {
	t.Parallel()

	manager, rootPath := newTestVersionManager(t)
	installPath := filepath.Join(rootPath, "OpenTofu")
	versionDir := filepath.Join(installPath, "1.8.0")
	if err := os.MkdirAll(versionDir, 0o755); err != nil {
		t.Fatalf("failed to create version directory: %v", err)
	}

	lockedFile := filepath.Join(versionDir, "tofu")
	f, err := os.OpenFile(lockedFile, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer f.Close()

	if runtime.GOOS != "windows" {
		if os.Geteuid() == 0 {
			t.Skip("skipping permission-based RemoveAll failure test as root")
		}
		if err = os.Chmod(installPath, 0o500); err != nil {
			t.Fatalf("failed to chmod installPath: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chmod(installPath, 0o755)
		})
	}

	if err = manager.UninstallMultiple([]string{"1.8.0"}); err == nil {
		t.Fatal("expected error when os.RemoveAll fails, got nil")
	}
}

func TestUninstallMultipleRejectsBatchWithInvalidEntryWithoutPartialDelete(t *testing.T) {
	t.Parallel()

	manager, rootPath := newTestVersionManager(t)
	installedDir := filepath.Join(rootPath, "OpenTofu", "1.8.0")
	siblingDir := filepath.Join(rootPath, "Terraform", "1.9.0")
	for _, dir := range []string{installedDir, siblingDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("failed to create directory %s: %v", dir, err)
		}
	}

	if err := manager.UninstallMultiple([]string{"1.8.0", "../Terraform"}); err == nil {
		t.Fatal("expected error for batch containing path traversal, got nil")
	}

	for _, dir := range []string{installedDir, siblingDir} {
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("expected %s to remain untouched, stat err: %v", dir, err)
		}
	}
}
