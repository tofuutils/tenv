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

package download

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

var (
	errOldBaseURL      = errors.New("invalid old base url")
	errOldBaseURLQuery = errors.New("old base url must not contain a query string or a fragment")
	errNewBaseURL      = errors.New("invalid new base url")
	errDownloadURL     = errors.New("invalid download url")
)

type RequestOption = func(*http.Request)

type ResponseChecker = func(*http.Response) error

func ApplyURLTransformer(urlTransformer URLTransformer, baseURLs ...string) ([]string, error) {
	transformedURLs := make([]string, len(baseURLs))
	for index, baseURL := range baseURLs {
		transformedURL, err := urlTransformer(baseURL)
		if err != nil {
			return nil, err
		}

		transformedURLs[index] = transformedURL
	}

	return transformedURLs, nil
}

func Bytes(ctx context.Context, url string, display func(string), checker ResponseChecker, requestOptions ...RequestOption) ([]byte, error) {
	display("Downloading " + url)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}

	for _, option := range requestOptions {
		option(request)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if err = checker(response); err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		// the query can hold a token
		displayURL := *request.URL
		displayURL.RawQuery = ""

		return nil, fmt.Errorf("unexpected HTTP status for %s : %s", displayURL.Redacted(), response.Status)
	}

	return io.ReadAll(response.Body)
}

func JSON(ctx context.Context, url string, display func(string), checker ResponseChecker, requestOptions ...RequestOption) (any, error) {
	data, err := Bytes(ctx, url, display, checker, requestOptions...)
	if err != nil {
		return nil, err
	}

	var value any
	err = json.Unmarshal(data, &value)

	return value, err
}

func NoDisplay(string) {}

type URLTransformer = func(string) (string, error)

func NewURLTransformer(prevBaseURL string, baseURL string) URLTransformer {
	if prevBaseURL == "" || baseURL == "" {
		return NoTransform
	}

	prevBase, err := url.Parse(prevBaseURL)
	if err != nil || prevBase.Opaque != "" {
		return failTransform(errOldBaseURL)
	}

	if strings.ContainsAny(prevBaseURL, "?#") {
		return failTransform(errOldBaseURLQuery)
	}

	base, err := url.Parse(baseURL)
	if err != nil || base.Opaque != "" {
		return failTransform(errNewBaseURL)
	}

	return func(urlValue string) (string, error) {
		parsed, err := url.Parse(urlValue)
		if err != nil {
			return "", errDownloadURL
		}

		subPath, ok := cutBase(parsed, prevBase)
		if !ok {
			return urlValue, nil
		}

		transformed := base.JoinPath(subPath)
		if parsed.RawQuery != "" {
			transformed.RawQuery = parsed.RawQuery
		}
		if parsed.Fragment != "" {
			transformed.Fragment, transformed.RawFragment = parsed.Fragment, parsed.RawFragment
		}

		return transformed.String(), nil
	}
}

func WithBasicAuth(username string, password string) RequestOption {
	return func(r *http.Request) {
		r.SetBasicAuth(username, password)
	}
}

func NoTransform(value string) (string, error) {
	return value, nil
}

func NoCheck(*http.Response) error {
	return nil
}

func cutBase(value *url.URL, base *url.URL) (string, bool) {
	if value.Scheme != base.Scheme {
		return "", false
	}

	if base.Host == "" && base.Path == "" {
		return "/" + strings.ReplaceAll(value.Host, "%", "%25") + value.EscapedPath(), true
	}

	if !strings.EqualFold(value.Host, base.Host) || !sameUser(value.User, base.User) {
		return "", false
	}

	subPath, ok := strings.CutPrefix(value.EscapedPath(), strings.TrimRight(base.EscapedPath(), "/"))
	if !ok || (subPath != "" && subPath[0] != '/') {
		return "", false
	}

	return subPath, true
}

func failTransform(err error) URLTransformer {
	return func(string) (string, error) {
		return "", err
	}
}

func sameUser(user1 *url.Userinfo, user2 *url.Userinfo) bool {
	password1, _ := user1.Password()
	password2, _ := user2.Password()

	return user1.Username() == user2.Username() && password1 == password2
}
