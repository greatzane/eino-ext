/*
 * Copyright 2024 CloudWeGo Authors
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
 */

package openai

import (
	"net/http"
	"net/url"
	"strings"
)

func dereferenceOrZero[T any](v *T) T {
	if v == nil {
		var t T
		return t
	}

	return *v
}

func dereferenceOrDefault[T any](v *T, d T) T {
	if v == nil {
		return d
	}

	return *v
}

// customRoundTripper wraps a RoundTripper to handle special URL cases
type customRoundTripper struct {
	base          http.RoundTripper
	customURL     string
	isCompleteURL bool
}

func (c *customRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	fmt.Printf(">>>[DEBUG] Original URL: %s\n", req.URL.String())
    fmt.Printf(">>>[DEBUG] customURL: %s, isCompleteURL: %t\n", c.customURL, c.isCompleteURL)

	if c.isCompleteURL && (strings.Contains(req.URL.Path, "/chat/completions") || strings.Contains(req.URL.Path, "/embeddings")) {
		// Replace the full URL with our custom URL when it's an OpenAI API request
		customURL, err := url.Parse(c.customURL)
		if err != nil {
			return nil, err
		}
		// Preserve the original query parameters and headers
		customURL.RawQuery = req.URL.RawQuery
		fmt.Printf(">>>[DEBUG] Replaced URL: %s\n", customURL.String())
		req.URL = customURL
	}
	return c.base.RoundTrip(req)
}
