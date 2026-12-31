//go:build !windows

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

package cmdproxy

import (
	"os"
	"os/exec"
	"syscall"

	configutils "github.com/tofuutils/tenv/v4/config/utils"
)

// Exec replaces the current process with the command, so the command directly receives every signal, once.
// When the output must be written to GITHUB_OUTPUT, the command still runs as a child process (see Run).
// Never return.
func Exec(cmd *exec.Cmd, gha bool, getenv configutils.GetenvFunc) {
	if gha {
		Run(cmd, gha, getenv)
	}

	err := cmd.Err
	if err == nil {
		// return only on failure
		err = syscall.Exec(cmd.Path, cmd.Args, cmd.Environ()) //nolint:gosec // same call as with os/exec
	}

	exitCode := 0
	exitWithErrorMsg(cmd.Path, err, &exitCode)
	os.Exit(exitCode)
}
