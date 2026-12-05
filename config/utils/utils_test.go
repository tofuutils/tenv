/*
 *
- Copyright 2026 tofuutils authors.
 *
- Licensed under the Apache License, Version 2.0 (the "License");
- you may not use this file except in compliance with the License.
- You may obtain a copy of the License at
 *
-     http://www.apache.org/licenses/LICENSE-2.0
 *
- Unless required by applicable law or agreed to in writing, software
- distributed under the License is distributed on an "AS IS" BASIS,
- WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
- See the License for the specific language governing permissions and
- limitations under the License.
 *
 */

package configutils

import "testing"

func newMockGetenv(env map[string]string) GetenvFunc {
	return func(key string) string {
		return env[key]
	}
}

func TestGetenvFuncBool(t *testing.T) {
	t.Parallel()

	getenv := newMockGetenv(map[string]string{
		"VALID_TRUE":  "true",
		"VALID_FALSE": "0",
		"INVALID":     "not_a_bool",
		"EMPTY":       "",
	})

	tests := []struct {
		name         string
		defaultValue bool
		key          string
		want         bool
		wantErr      bool
	}{
		{name: "valid true", defaultValue: false, key: "VALID_TRUE", want: true},
		{name: "valid false", defaultValue: true, key: "VALID_FALSE", want: false},
		{name: "missing key uses default true", defaultValue: true, key: "MISSING", want: true},
		{name: "empty value uses default false", defaultValue: false, key: "EMPTY", want: false},
		{name: "invalid bool returns error", defaultValue: true, key: "INVALID", want: false, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := getenv.Bool(tc.defaultValue, tc.key)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Bool() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Bool() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGetenvFuncBoolFallback(t *testing.T) {
	t.Parallel()

	getenv := newMockGetenv(map[string]string{
		"PRIMARY_TRUE": "true",
		"FALLBACK_ONE": "1",
		"INVALID":      "invalid",
	})

	tests := []struct {
		name         string
		defaultValue bool
		keys         []string
		want         bool
		wantErr      bool
	}{
		{name: "first key present", defaultValue: false, keys: []string{"PRIMARY_TRUE", "FALLBACK_ONE"}, want: true},
		{name: "falls back to second key", defaultValue: false, keys: []string{"MISSING", "FALLBACK_ONE"}, want: true},
		{name: "all keys missing uses default", defaultValue: true, keys: []string{"MISSING_1", "MISSING_2"}, want: true},
		{name: "no keys uses default", defaultValue: false, keys: nil, want: false},
		{name: "invalid first non-empty key errors", defaultValue: false, keys: []string{"INVALID", "PRIMARY_TRUE"}, want: false, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := getenv.BoolFallback(tc.defaultValue, tc.keys...)
			if (err != nil) != tc.wantErr {
				t.Fatalf("BoolFallback() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("BoolFallback() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGetenvFuncFallback(t *testing.T) {
	t.Parallel()

	getenv := newMockGetenv(map[string]string{
		"FIRST":  "val1",
		"SECOND": "val2",
	})

	tests := []struct {
		name string
		keys []string
		want string
	}{
		{name: "returns first matching key", keys: []string{"FIRST", "SECOND"}, want: "val1"},
		{name: "skips missing and returns second", keys: []string{"MISSING", "SECOND"}, want: "val2"},
		{name: "returns empty when none found", keys: []string{"MISSING_1", "MISSING_2"}, want: ""},
		{name: "returns empty when no keys provided", keys: nil, want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := getenv.Fallback(tc.keys...); got != tc.want {
				t.Errorf("Fallback() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGetenvFuncPresent(t *testing.T) {
	t.Parallel()

	getenv := newMockGetenv(map[string]string{
		"SET":   "value",
		"EMPTY": "",
	})

	if !getenv.Present("SET") {
		t.Error("Present(\"SET\") = false, want true")
	}
	if getenv.Present("EMPTY") {
		t.Error("Present(\"EMPTY\") = true, want false")
	}
	if getenv.Present("MISSING") {
		t.Error("Present(\"MISSING\") = true, want false")
	}
}

func TestGetenvFuncWithDefault(t *testing.T) {
	t.Parallel()

	getenv := newMockGetenv(map[string]string{
		"SET": "custom",
	})

	if got := getenv.WithDefault("fallback", "SET"); got != "custom" {
		t.Errorf("WithDefault() = %q, want %q", got, "custom")
	}
	if got := getenv.WithDefault("fallback", "MISSING"); got != "fallback" {
		t.Errorf("WithDefault() = %q, want %q", got, "fallback")
	}
}