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

package atmosretriever_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/tofuutils/tenv/v4/config"
	"github.com/tofuutils/tenv/v4/pkg/loghelper"
	atmosretriever "github.com/tofuutils/tenv/v4/versionmanager/retriever/atmos"
)

// Without checksum validation, the error page must not be installed as the atmos binary.
func TestInstallMissingVersion(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	conf, err := config.DefaultConfig()
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}

	conf.Atmos.RemoteURL = server.URL
	conf.Displayer = loghelper.InertDisplayer
	conf.Validation = config.NoValidation

	targetPath := filepath.Join(t.TempDir(), "1.2.3")
	if err = atmosretriever.Make(&conf).Install(t.Context(), "1.2.3", targetPath); err == nil {
		t.Error("Should fail when the version does not exist")
	}

	if _, err = os.Stat(targetPath); !os.IsNotExist(err) {
		t.Error("Nothing should be installed, get :", err)
	}
}
