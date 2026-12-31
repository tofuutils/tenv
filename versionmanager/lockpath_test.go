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
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tofuutils/tenv/v4/config"
	"github.com/tofuutils/tenv/v4/config/envname"
	"github.com/tofuutils/tenv/v4/pkg/loghelper"
	"github.com/tofuutils/tenv/v4/versionmanager"
)

// lockChecker records if the lock file exists during the installation.
type lockChecker struct {
	lockFilePath string
	locked       bool
}

func (c *lockChecker) Install(_ context.Context, _ string, _ string) error {
	_, err := os.Stat(c.lockFilePath)
	c.locked = err == nil

	return nil
}

func (c *lockChecker) ListVersions(_ context.Context) ([]string, error) {
	return nil, nil
}

func TestLockFollowsRootPath(t *testing.T) { //nolint:paralleltest // use t.Setenv
	envRootPath, flagRootPath, lockPath := t.TempDir(), t.TempDir(), t.TempDir()

	for _, testCase := range []struct {
		name         string
		envLockPath  string
		flagRootPath string
		expectedDir  string
	}{
		{name: "root path from env", expectedDir: envRootPath},
		{name: "root path overridden by flag", flagRootPath: flagRootPath, expectedDir: flagRootPath},
		{name: "explicit lock path", envLockPath: lockPath, flagRootPath: flagRootPath, expectedDir: lockPath},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv(envname.TenvRootPath, envRootPath)
			t.Setenv(envname.TenvLockPath, testCase.envLockPath)

			conf, err := config.InitConfigFromEnv()
			if err != nil {
				t.Fatal("Unexpected error : ", err)
			}
			conf.Displayer = loghelper.InertDisplayer
			if testCase.flagRootPath != "" {
				conf.RootPath = testCase.flagRootPath // as done by the --root-path flag
			}

			checker := &lockChecker{lockFilePath: filepath.Join(testCase.expectedDir, "Tool.lock")}
			manager := versionmanager.Make(&conf, "TEST_", "Tool", nil, checker, nil)
			if err = manager.Install(context.Background(), "1.0.0"); err != nil {
				t.Fatal("Unexpected error : ", err)
			}

			if !checker.locked {
				t.Error("No lock file during installation at : ", checker.lockFilePath)
			}
		})
	}
}
