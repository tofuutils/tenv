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

package download_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/tofuutils/tenv/v4/pkg/download"
)

func TestURLTransformer(t *testing.T) {
	t.Parallel()

	urlTransformer := download.NewURLTransformer("https://releases.hashicorp.com", "http://localhost:8080")

	value, err := urlTransformer("https://releases.hashicorp.com/terraform/1.7.0/terraform_1.7.0_linux_386.zip")
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}

	if value != "http://localhost:8080/terraform/1.7.0/terraform_1.7.0_linux_386.zip" {
		t.Error("Unexpected result, get :", value)
	}
}

func TestURLTransformerPrefix(t *testing.T) {
	t.Parallel()

	urlTransformer := download.NewURLTransformer("https://github.com", "https://go.dev")

	initialValue := "https://releases.hashicorp.com/terraform/1.7.0/terraform_1.7.0_darwin_amd64.zip"
	value, err := urlTransformer(initialValue)
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}

	if value != initialValue {
		t.Error("Unexpected result, get :", value)
	}
}

func TestURLTransformerSlash(t *testing.T) {
	t.Parallel()

	urlTransformer := download.NewURLTransformer("https://releases.hashicorp.com/", "http://localhost")

	value, err := urlTransformer("https://releases.hashicorp.com/terraform/1.7.0/terraform_1.7.0_darwin_amd64.zip")
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}

	if value != "http://localhost/terraform/1.7.0/terraform_1.7.0_darwin_amd64.zip" {
		t.Error("Unexpected result, get :", value)
	}
}

func TestBytesHTTPStatus(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = w.Write([]byte("content"))
	}))
	defer server.Close()

	data, err := download.Bytes(t.Context(), server.URL+"/present", download.NoDisplay, download.NoCheck)
	if err != nil {
		t.Fatal("Unexpected error :", err)
	}

	if string(data) != "content" {
		t.Error("Unexpected result, get :", string(data))
	}

	data, err = download.Bytes(t.Context(), server.URL+"/missing?token=secret", download.NoDisplay, download.NoCheck)
	if err == nil {
		t.Fatal("Should fail on a missing file, get :", string(data))
	}

	if message := err.Error(); !strings.Contains(message, server.URL+"/missing") || !strings.Contains(message, "404 Not Found") {
		t.Error("Error should contain the url and the status, get :", message)
	}

	if message := err.Error(); strings.Contains(message, "secret") {
		t.Error("Error should not contain the query, get :", message)
	}
}

func TestURLTransformerCases(t *testing.T) {
	t.Parallel()

	const (
		githubURL = "https://github.com"
		mirrorURL = "https://mirror.internal/github"
	)

	tests := []struct {
		name     string
		prevBase string
		base     string
		value    string
		want     string
	}{
		{name: "query kept", prevBase: githubURL, base: mirrorURL, value: "https://github.com/a/b.zip?token=a%2Fb&x=1", want: "https://mirror.internal/github/a/b.zip?token=a%2Fb&x=1"},
		{name: "query of new base kept", prevBase: githubURL, base: mirrorURL + "?key=1", value: "https://github.com/a/b.zip", want: "https://mirror.internal/github/a/b.zip?key=1"},
		{name: "query of value wins", prevBase: githubURL, base: mirrorURL + "?key=1", value: "https://github.com/a/b.zip?token=x", want: "https://mirror.internal/github/a/b.zip?token=x"},
		{name: "fragment kept", prevBase: githubURL, base: mirrorURL, value: "https://github.com/a/b.zip#part", want: "https://mirror.internal/github/a/b.zip#part"},
		{name: "escaped path kept", prevBase: githubURL, base: mirrorURL, value: "https://github.com/a%2Fb/c%20d.zip", want: "https://mirror.internal/github/a%2Fb/c%20d.zip"},
		{name: "host case ignored", prevBase: "https://GitHub.com", base: mirrorURL, value: "https://github.com/a/b.zip", want: "https://mirror.internal/github/a/b.zip"},
		{name: "path prefix", prevBase: "https://github.com/org/", base: mirrorURL, value: "https://github.com/org/b.zip", want: "https://mirror.internal/github/b.zip"},
		{name: "any host", prevBase: "https://", base: mirrorURL, value: "https://github.com/a/b.zip?token=x", want: "https://mirror.internal/github/github.com/a/b.zip?token=x"},
		{name: "any host with port", prevBase: "https://", base: mirrorURL, value: "https://github.com:8443/a/b.zip", want: "https://mirror.internal/github/github.com:8443/a/b.zip"},
		{name: "any host with IPv6 zone", prevBase: "https://", base: mirrorURL, value: "https://[fe80::1%25eth0]:8443/a/b.zip", want: "https://mirror.internal/github/[fe80::1%25eth0]:8443/a/b.zip"},
		{name: "any host other scheme", prevBase: "https://", base: mirrorURL, value: "http://github.com/a/b.zip", want: "http://github.com/a/b.zip"},
		{name: "any host with user", prevBase: "https://", base: mirrorURL, value: githubWithUser("secret") + "/a/b.zip", want: "https://mirror.internal/github/github.com/a/b.zip"},
		{name: "same user", prevBase: githubWithUser("secret"), base: mirrorURL, value: githubWithUser("secret") + "/a/b.zip", want: "https://mirror.internal/github/a/b.zip"},
		{name: "user only in value", prevBase: githubURL, base: mirrorURL, value: githubWithUser("secret") + "/a/b.zip", want: githubWithUser("secret") + "/a/b.zip"},
		{name: "user only in previous base", prevBase: githubWithUser("secret"), base: mirrorURL, value: "https://github.com/a/b.zip", want: "https://github.com/a/b.zip"},
		{name: "other password", prevBase: githubWithUser("secret"), base: mirrorURL, value: githubWithUser("other") + "/a/b.zip", want: githubWithUser("other") + "/a/b.zip"},
		{name: "longer host", prevBase: githubURL, base: mirrorURL, value: "https://github.com.example.org/a/b.zip", want: "https://github.com.example.org/a/b.zip"},
		{name: "other port", prevBase: githubURL, base: mirrorURL, value: "https://github.com:8443/a/b.zip", want: "https://github.com:8443/a/b.zip"},
		{name: "other scheme", prevBase: githubURL, base: mirrorURL, value: "http://github.com/a/b.zip", want: "http://github.com/a/b.zip"},
		{name: "longer path segment", prevBase: "https://github.com/org", base: mirrorURL, value: "https://github.com/organization/b.zip", want: "https://github.com/organization/b.zip"},
		{name: "empty previous base", prevBase: "", base: mirrorURL, value: "https://github.com/a/b.zip", want: "https://github.com/a/b.zip"},
		{name: "empty new base", prevBase: githubURL, base: "", value: "https://github.com/a/b.zip", want: "https://github.com/a/b.zip"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := download.NewURLTransformer(test.prevBase, test.base)(test.value)
			if err != nil {
				t.Fatal("Unexpected error :", err)
			}

			if got != test.want {
				t.Errorf("Unexpected result, get : %s, want : %s", got, test.want)
			}
		})
	}
}

func TestURLTransformerInvalid(t *testing.T) {
	t.Parallel()

	const (
		validURL   = "https://github.com"
		invalidURL = "https://github.com/%zz"
	)

	tests := []struct {
		name     string
		prevBase string
		base     string
		value    string
		want     string
	}{
		{name: "previous base", prevBase: invalidURL, base: validURL, value: validURL, want: "invalid old base url"},
		{name: "previous base without slashes", prevBase: "https:github.com", base: validURL, value: validURL, want: "invalid old base url"},
		{name: "previous base with query", prevBase: validURL + "/get?file=", base: validURL, value: validURL, want: "must not contain a query string"},
		{name: "previous base with fragment", prevBase: validURL + "#part", base: validURL, value: validURL, want: "must not contain a query string"},
		{name: "previous base with empty query", prevBase: validURL + "?", base: validURL, value: validURL, want: "must not contain a query string"},
		{name: "previous base with empty fragment", prevBase: validURL + "#", base: validURL, value: validURL, want: "must not contain a query string"},
		{name: "new base", prevBase: validURL, base: invalidURL, value: validURL, want: "invalid new base url"},
		{name: "new base without slashes", prevBase: validURL, base: "localhost:8080", value: validURL, want: "invalid new base url"},
		{name: "new base without match", prevBase: validURL, base: invalidURL, value: "https://example.org", want: "invalid new base url"},
		{name: "value", prevBase: validURL, base: validURL, value: invalidURL, want: "invalid download url"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := download.NewURLTransformer(test.prevBase, test.base)(test.value)
			if err == nil {
				t.Fatal("Expected an error, get :", got)
			}

			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("Unexpected error, get : %v, want : %s", err, test.want)
			}
		})
	}
}

func githubWithUser(password string) string {
	githubURL := url.URL{Scheme: "https", User: url.UserPassword("ci", password), Host: "github.com"}

	return githubURL.String()
}

func TestURLTransformerHidesPassword(t *testing.T) {
	t.Parallel()

	const validURL = "https://github.com"

	invalidURL := githubWithUser("secret") + "/%zz"
	for _, transformer := range []download.URLTransformer{
		download.NewURLTransformer(invalidURL, validURL),
		download.NewURLTransformer(validURL, invalidURL),
		download.NewURLTransformer(validURL, validURL),
	} {
		_, err := transformer(invalidURL)
		if err == nil {
			t.Fatal("Expected an error")
		}

		if strings.Contains(err.Error(), "secret") {
			t.Error("Password found in error :", err)
		}
	}
}
