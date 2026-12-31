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

package cmdproxy_test

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/tofuutils/tenv/v4/pkg/cmdproxy"
)

const (
	modeEnvName = "TENV_TEST_PROXY_MODE"
	modeExec    = "exec"
	modeGha     = "gha"

	// answer to SIGTERM like terraform : clean, then exit.
	proxiedScript = `trap 'echo stopping; echo cleaned; exit 3' TERM
echo ready
i=0
while [ $i -lt 100 ]; do sleep 0.1; i=$((i+1)); done
echo "never stopped"`
)

// Not a real test, run the proxy in a child process, since it always ends it.
func TestProxyHelper(t *testing.T) { //nolint:paralleltest // never returns when used as helper
	mode := os.Getenv(modeEnvName)
	if mode == "" {
		t.Skip("used by other tests")
	}

	cmd := exec.CommandContext(t.Context(), "sh", "-c", proxiedScript)
	cmdproxy.Exec(cmd, mode == modeGha, os.Getenv)
}

func TestExecSigterm(t *testing.T) {
	t.Parallel()

	// signal only the proxy, like docker stop
	output, exitCode := runProxy(t, modeExec, "", func(pid int) error {
		return syscall.Kill(pid, syscall.SIGTERM)
	})
	checkStopped(t, output, exitCode)
}

func TestExecSigtermGroup(t *testing.T) {
	t.Parallel()

	// signal the whole process group, like the timeout command
	output, exitCode := runProxy(t, modeExec, "", func(pid int) error {
		return syscall.Kill(-pid, syscall.SIGTERM)
	})
	checkStopped(t, output, exitCode)
}

func TestExecSigtermGroupGithubActions(t *testing.T) {
	t.Parallel()

	outputPath := filepath.Join(t.TempDir(), "output")
	output, exitCode := runProxy(t, modeGha, outputPath, func(pid int) error {
		return syscall.Kill(-pid, syscall.SIGTERM)
	})
	checkStopped(t, output, exitCode)

	written, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}
	if content := string(written); !strings.Contains(content, "cleaned") || !strings.Contains(content, "exitcode<<") {
		t.Error("Incomplete GITHUB_OUTPUT :", content)
	}
}

func checkStopped(t *testing.T, output string, exitCode int) {
	t.Helper()

	if exitCode != 3 {
		t.Error("Expected the exit code of the command (3), got :", exitCode)
	}
	if count := strings.Count(output, "stopping"); count != 1 {
		t.Error("Expected the command to be stopped once, got :", count, output)
	}
	if !strings.Contains(output, "cleaned") {
		t.Error("The command did not clean before exit :", output)
	}
}

func runProxy(t *testing.T, mode string, outputPath string, stop func(pid int) error) (string, int) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestProxyHelper$") //nolint:gosec // runs this test binary again
	cmd.Env = append(os.Environ(), modeEnvName+"="+mode, "GITHUB_OUTPUT="+outputPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 20 * time.Second

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal("Unexpected error :", err)
	}

	reader := bufio.NewReader(stdout)
	if line, err := reader.ReadString('\n'); err != nil || line != "ready\n" {
		t.Fatal("Command not started :", line, err)
	}
	if err = stop(cmd.Process.Pid); err != nil {
		t.Fatal("Unexpected error :", err)
	}

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}

	var exitErr *exec.ExitError
	if err = cmd.Wait(); err != nil && !errors.As(err, &exitErr) {
		t.Fatal("Unexpected error :", err)
	}

	return string(output), cmd.ProcessState.ExitCode()
}
