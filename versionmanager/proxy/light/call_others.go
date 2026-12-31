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

package lightproxy

import (
	"os"
	"os/exec"
	"syscall"

	"github.com/tofuutils/tenv/v4/config/cmdconst"
)

// Replace the current process, so tenv directly receives every signal, once.
func callTenv(execName string, cmdArgs []string) {
	cmd := exec.Command(cmdconst.TenvName, cmdArgs...) //nolint
	if cmd.Err != nil {
		exitWithErrorMsg(execName, cmd.Err)
	}

	// return only on failure
	exitWithErrorMsg(execName, syscall.Exec(cmd.Path, cmd.Args, os.Environ())) //nolint:gosec // same call as with os/exec
}
