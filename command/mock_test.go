/*
 * SPDX-FileCopyrightText: 2025 Pexip AS
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package command

import (
	"context"
	"io"
	"time"

	"github.com/pexip/go-infinity-sdk/v43/types"
	"github.com/stretchr/testify/mock"
)

// mockHTTPClient is a testify mock implementing HTTPClient
type mockHTTPClient struct {
	mock.Mock
}

var _ HTTPClient = (*mockHTTPClient)(nil)

// newMockHTTPClient creates a new mock HTTP client
func newMockHTTPClient() *mockHTTPClient {
	return &mockHTTPClient{}
}

// PostJSON performs a POST request with JSON body and unmarshals the JSON response
func (m *mockHTTPClient) PostJSON(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	args := m.Called(ctx, endpoint, body, result)
	return args.Error(0)
}

// PostMultipartFormWithTimeout performs a POST request with multipart form data using a per-request timeout
func (m *mockHTTPClient) PostMultipartFormWithTimeout(ctx context.Context, endpoint string, fields map[string]string, fileFieldName string, filename string, fileContent io.Reader, timeout time.Duration, result interface{}) (*types.PostResponse, error) {
	args := m.Called(ctx, endpoint, fields, fileFieldName, filename, fileContent, timeout, result)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.PostResponse), args.Error(1)
}
