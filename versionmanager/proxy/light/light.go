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

package lightproxy

import (
	"fmt"
	"os"

	"github.com/tofuutils/tenv/v4/config/cmdconst"
)

// Always call os.Exit or replace the current process.
func Exec(execName string) {
	cmdArgs := make([]string, len(os.Args)+1)
	cmdArgs[0], cmdArgs[1] = cmdconst.CallSubCmd, execName
	copy(cmdArgs[2:], os.Args[1:])

	// proxy to selected version
	callTenv(execName, cmdArgs)
}

func exitWithErrorMsg(execName string, err error) {
	fmt.Println("Failure during", execName, "call :", err) //nolint
	os.Exit(cmdconst.BasicErrorExitCode)
}
