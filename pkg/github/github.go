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

package github

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/tofuutils/tenv/v4/pkg/apimsg"
	"github.com/tofuutils/tenv/v4/pkg/download"
	versionfinder "github.com/tofuutils/tenv/v4/versionmanager/semantic/finder"
)

const (
	Download = "download"
	Releases = "releases"

	pageQuery = "?page="

	maxErrorBodySize = 512
)

var errContinue = errors.New("continue")

func AssetDownloadURL(ctx context.Context, tag string, searchedAssetNames []string, githubReleaseURL string, githubToken string, display func(string)) ([]string, error) {
	releaseURL, err := url.JoinPath(githubReleaseURL, "tags", tag)
	if err != nil {
		return nil, err
	}

	display(apimsg.MsgFetchRelease + releaseURL)

	authorizationHeader := buildAuthorizationHeader(githubToken)
	value, err := apiGetRequest(ctx, releaseURL, authorizationHeader)
	if err != nil {
		return nil, err
	}

	object, _ := value.(map[string]any)
	baseAssetsURL, ok := object["assets_url"].(string)
	if !ok {
		return nil, apimsg.ErrReturn
	}

	waited := len(searchedAssetNames)
	searchedAssetNameSet := make(map[string]struct{}, waited)
	for _, searchAssetName := range searchedAssetNames {
		searchedAssetNameSet[searchAssetName] = struct{}{}
	}

	page := 1
	assets := make(map[string]string, waited)
	baseAssetsURL += pageQuery
	for {
		assetsURL := baseAssetsURL + strconv.Itoa(page)
		value, err = apiGetRequest(ctx, assetsURL, authorizationHeader)
		if err != nil {
			return nil, err
		}

		if err = extractAssets(assets, searchedAssetNameSet, waited, value); err == nil {
			assetURLs := make([]string, 0, waited)
			for _, searchAssetName := range searchedAssetNames {
				assetURLs = append(assetURLs, assets[searchAssetName])
			}

			return assetURLs, nil
		} else if !errors.Is(err, errContinue) {
			return nil, err
		}
		page++
	}
}

func ListReleases(ctx context.Context, githubReleaseURL string, githubToken string) ([]string, error) {
	basePageURL := githubReleaseURL + pageQuery
	authorizationHeader := buildAuthorizationHeader(githubToken)

	page := 1
	var releases []string
	for {
		pageURL := basePageURL + strconv.Itoa(page)
		value, err := apiGetRequest(ctx, pageURL, authorizationHeader)
		if err != nil {
			return nil, err
		}

		releases, err = extractReleases(releases, value)
		if err == nil {
			return releases, nil
		} else if !errors.Is(err, errContinue) {
			return nil, err
		}
		page++
	}
}

func apiGetRequest(ctx context.Context, callURL string, authorizationHeader string) (any, error) {
	return download.JSON(ctx, callURL, download.NoDisplay, checkRateLimit, func(request *http.Request) {
		request.Header.Set("Accept", "application/vnd.github+json")
		if authorizationHeader != "" {
			request.Header.Set("Authorization", authorizationHeader)
		}
		request.Header.Set("X-GitHub-Api-Version", "2022-11-28") //nolint
	})
}

func checkRateLimit(resp *http.Response) error {
	rateLimitRemaining := resp.Header.Get("X-Ratelimit-Remaining")
	if resp.StatusCode != http.StatusOK && rateLimitRemaining == "0" {
		return apimsg.ErrRateLimit
	}

	if resp.StatusCode != http.StatusOK {
		// Non-200 responses (e.g., transient GitHub 5xx or HTML error pages) were
		// previously parsed as JSON, and a failed field assertion then only returned
		// the context-less "unexpected value returned by API". Include the status
		// code and a response body summary here so the real failure reason is
		// visible in verbose/trace logs.
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodySize))
		if readErr != nil {
			return fmt.Errorf("GitHub API returned HTTP %d (failed to read response body: %w)", resp.StatusCode, readErr)
		}

		return fmt.Errorf("GitHub API returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}

func buildAuthorizationHeader(token string) string {
	if token == "" {
		return ""
	}

	return "Bearer " + token
}

func extractAssets(assets map[string]string, searchedAssetNameSet map[string]struct{}, waited int, value any) error {
	values, ok := value.([]any)
	if !ok {
		return apimsg.ErrReturn
	}

	if len(values) == 0 {
		return apimsg.ErrAsset
	}

	for _, value := range values {
		object, _ := value.(map[string]any)
		assetName, ok := object["name"].(string) //nolint
		if !ok {
			return apimsg.ErrReturn
		}

		if _, ok := searchedAssetNameSet[assetName]; !ok {
			continue
		}

		downloadURL, ok := object["browser_download_url"].(string)
		if !ok {
			return apimsg.ErrReturn
		}
		assets[assetName] = downloadURL

		if len(assets) == waited {
			return nil
		}
	}

	return errContinue
}

func extractReleases(releases []string, value any) ([]string, error) {
	values, ok := value.([]any)
	if !ok {
		return nil, apimsg.ErrReturn
	}

	if len(values) == 0 {
		return releases, nil
	}

	for _, value := range values {
		version := extractVersion(value)
		if version == "" {
			return nil, apimsg.ErrReturn
		}
		releases = append(releases, version)
	}

	return releases, errContinue
}

func extractVersion(value any) string {
	object, _ := value.(map[string]any)
	version, _ := object["tag_name"].(string)

	return versionfinder.Find(version)
}
