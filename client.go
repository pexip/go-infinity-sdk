/*
 * SPDX-FileCopyrightText: 2025 Pexip AS
 *
 * SPDX-License-Identifier: Apache-2.0
 */

// Package infinity provides a comprehensive Go client library for the Pexip Infinity Management API.
// It offers complete support for all four API categories: Configuration, status, history, and command APIs
// with features including type-safe operations, automatic retry with exponential backoff, and flexible authentication.
package infinity

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pexip/go-infinity-sdk/v43/auth"
	"github.com/pexip/go-infinity-sdk/v43/command"
	"github.com/pexip/go-infinity-sdk/v43/config"
	"github.com/pexip/go-infinity-sdk/v43/history"
	"github.com/pexip/go-infinity-sdk/v43/status"
	"github.com/pexip/go-infinity-sdk/v43/types"
)

const (
	DefaultBaseURL           = "https://admin.example.com"
	DefaultTimeout           = 30 * time.Second
	APIPrefix                = "/api/admin/"
	DefaultMaxRetries        = 3
	DefaultBackoffMin        = 1 * time.Second
	DefaultBackoffMax        = 30 * time.Second
	DefaultBackoffMultiplier = 2.0
	DefaultJitterFactor      = 0.1
)

// Client represents a Pexip Infinity Management API client
type Client struct {
	baseURL     *url.URL
	httpClient  *http.Client
	auth        auth.Authenticator
	retryConfig *RetryConfig
	userAgent   string

	// API services
	config  *config.Service
	status  *status.Service
	history *history.Service
	command *command.Service
}

// New creates a new Infinity API client with the given options
func New(options ...ClientOption) (*Client, error) {
	baseURL, err := url.Parse(DefaultBaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse default base URL: %w", err)
	}

	c := &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		retryConfig: DefaultRetryConfig(),
	}

	for _, option := range options {
		if err = option(c); err != nil {
			return nil, err
		}
	}

	// Initialize API services
	c.config = config.New(c)
	c.status = status.New(c)
	c.history = history.New(c)
	c.command = command.New(c)

	return c, nil
}

// Request represents an API request
type Request struct {
	Method      string
	Endpoint    string
	Body        interface{}
	QueryParams url.Values
	Headers     map[string]string
	// Timeout overrides the HTTP client's timeout for this request when greater than zero.
	// Use it for long-running requests such as large file uploads.
	Timeout time.Duration
}

// Response represents an API response
type Response struct {
	StatusCode int
	Body       []byte
	Headers    http.Header
}

// DoRequest performs an HTTP request to the Infinity API with retry logic
func (c *Client) DoRequest(ctx context.Context, req *Request) (*Response, error) {
	fullURL := c.baseURL.JoinPath(APIPrefix, strings.TrimPrefix(req.Endpoint, "/"))
	if req.QueryParams != nil {
		fullURL.RawQuery = req.QueryParams.Encode()
	}

	// Pre-marshal request body once for all retries
	var err error
	var bodyReader io.Reader
	var bodyBytes []byte
	var contentTypeHeader string
	var acceptHeader string

	if req.Body != nil {
		switch req.Body.(type) {
		case io.Reader:
			acceptHeader = "application/json"
			bodyReader = req.Body.(io.Reader)
		default:
			acceptHeader = "application/json"
			contentTypeHeader = "application/json"
			if bodyBytes, err = json.Marshal(req.Body); err != nil {
				return nil, fmt.Errorf("failed to marshal request body: %w", err)
			}
			bodyReader = bytes.NewReader(bodyBytes)
		}
	}

	// Record where a seekable body starts so retries resend exactly the same bytes. The
	// reader may already be positioned past a prefix the caller doesn't want sent.
	bodySeeker, bodySeekable := bodyReader.(io.Seeker)
	var bodyStart int64
	if bodySeekable {
		// Pipes and similar streams implement io.Seeker but fail to seek; treat them as non-seekable
		if bodyStart, err = bodySeeker.Seek(0, io.SeekCurrent); err != nil {
			bodySeekable = false
		}
	}

	httpClient := c.httpClient
	if req.Timeout > 0 {
		clientCopy := *c.httpClient
		clientCopy.Timeout = req.Timeout
		httpClient = &clientCopy
	}

	// Perform the request with retry logic
	var lastError error
	var lastResponse *Response
	var httpReq *http.Request
	var resp *http.Response
	for attempt := 0; attempt <= c.retryConfig.MaxRetries; attempt++ {
		// Check context cancellation before each attempt
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Rewind seekable bodies to their starting position so retries resend the same payload
		if bodySeekable && attempt > 0 {
			if _, err = bodySeeker.Seek(bodyStart, io.SeekStart); err != nil {
				return nil, fmt.Errorf("failed to rewind request body for retry: %w", err)
			}
		}

		if httpReq, err = http.NewRequestWithContext(ctx, req.Method, fullURL.String(), bodyReader); err != nil {
			return nil, fmt.Errorf("failed to create HTTP request: %w", err)
		}

		// Set default headers
		if len(contentTypeHeader) > 0 {
			httpReq.Header.Set("Content-Type", contentTypeHeader)
		}
		if len(acceptHeader) > 0 {
			httpReq.Header.Set("Accept", acceptHeader)
		}

		// Set User-Agent header if configured
		if c.userAgent != "" {
			httpReq.Header.Set("User-Agent", c.userAgent)
		}

		// Set custom headers
		for key, value := range req.Headers {
			httpReq.Header.Set(key, value)
		}

		// Apply authentication
		if c.auth != nil {
			if err = c.auth.Authenticate(httpReq); err != nil {
				return nil, fmt.Errorf("failed to authenticate request: %w", err)
			}
		}

		// Perform the HTTP request
		if resp, err = httpClient.Do(httpReq); err != nil {
			lastError = err

			// Check if this error should be retried
			if attempt < c.retryConfig.MaxRetries && c.retryConfig.IsRetriable(0, err) {
				if !c.sleepWithContext(ctx, c.retryConfig.CalculateBackoff(attempt+1)) {
					return nil, ctx.Err()
				}
				continue
			}
			// No more retries or error is not retriable
			return nil, fmt.Errorf("failed to perform HTTP request after %d attempts: %w", attempt+1, err)
		}

		// Read response body
		var respBody []byte
		respBody, err = io.ReadAll(resp.Body)
		_ = resp.Body.Close() // Always close the body
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}

		response := &Response{
			StatusCode: resp.StatusCode,
			Body:       respBody,
			Headers:    resp.Header,
		}

		// Check if we should retry based on status code
		if resp.StatusCode >= 400 {
			lastResponse = response

			// Check if this status code should be retried
			if attempt < c.retryConfig.MaxRetries && c.retryConfig.IsRetriable(resp.StatusCode, nil) {
				if !c.sleepWithContext(ctx, c.retryConfig.CalculateBackoff(attempt+1)) {
					return nil, ctx.Err()
				}
				continue
			}

			// No more retries or status code is not retriable - return error
			return response, c.handleAPIError(response)
		}

		// Success - return the response
		return response, nil
	}

	// This should not be reached, but handle it just in case
	if lastResponse != nil {
		return lastResponse, c.handleAPIError(lastResponse)
	}
	return nil, fmt.Errorf("request failed after %d attempts: %w", c.retryConfig.MaxRetries+1, lastError)
}

// handleAPIError processes API error responses
func (c *Client) handleAPIError(resp *Response) error {
	details := ""
	if len(resp.Body) > 0 {
		details = string(resp.Body)
	}

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Message:    http.StatusText(resp.StatusCode),
		Details:    details,
	}

	// Try to parse error details from response body using the APIError's UnmarshalJSON method
	if len(resp.Body) > 0 {
		_ = json.Unmarshal(resp.Body, apiErr)
	}
	return apiErr
}

func (c *Client) Config() *config.Service {
	return c.config
}

func (c *Client) Status() *status.Service {
	return c.status
}

func (c *Client) History() *history.Service {
	return c.history
}

func (c *Client) Command() *command.Service {
	return c.command
}

// GetJSON performs a GET request and unmarshal the JSON response
func (c *Client) GetJSON(ctx context.Context, endpoint string, queryParams *url.Values, result interface{}) error {
	if queryParams != nil && len(*queryParams) > 0 {
		return c.performJSONRequestWithQueryParams(ctx, http.MethodGet, endpoint, nil, *queryParams, result)
	}
	return c.performJSONRequest(ctx, http.MethodGet, endpoint, nil, result)
}

// PostJSON performs a POST request with JSON body and unmarshal the JSON response
func (c *Client) PostJSON(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	return c.performJSONRequest(ctx, http.MethodPost, endpoint, body, result)
}

// PutJSON performs a PUT request with JSON body and unmarshal the JSON response
func (c *Client) PutJSON(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	return c.performJSONRequest(ctx, http.MethodPut, endpoint, body, result)
}

// PatchJSON performs a PATCH request with JSON body and unmarshal the JSON response
func (c *Client) PatchJSON(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	return c.performJSONRequest(ctx, http.MethodPatch, endpoint, body, result)
}

// DeleteJSON performs a DELETE request and unmarshal the JSON response
func (c *Client) DeleteJSON(ctx context.Context, endpoint string, result interface{}) error {
	return c.performJSONRequest(ctx, http.MethodDelete, endpoint, nil, result)
}

// PostWithResponse performs a POST request and returns both the response body and location header
func (c *Client) PostWithResponse(ctx context.Context, endpoint string, body interface{}, result interface{}) (*types.PostResponse, error) {
	req := &Request{
		Method:   http.MethodPost,
		Endpoint: endpoint,
		Body:     body,
	}

	resp, err := c.DoRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	postResp := &types.PostResponse{
		Body:        resp.Body,
		ResourceURI: resp.Headers.Get("Location"),
	}

	if result != nil {
		if err = unmarshalResponseBodyAuto(resp.Body, result); err != nil {
			return postResp, err
		}
	}

	return postResp, nil
}

func (c *Client) PostMultipartFormWithFieldsAndResponse(ctx context.Context, endpoint string, fields map[string]string, fileFieldName string, filename string, fileContent io.Reader, result interface{}) (*types.PostResponse, error) {
	return c.performMultipartFormRequestWithFieldsAndResponse(ctx, http.MethodPost, endpoint, fields, fileFieldName, filename, fileContent, 0, result)
}

func (c *Client) PostMultipartFormWithFieldsAndResponseUUID(ctx context.Context, endpoint string, fields map[string]string, fileFieldName string, filename string, fileContent io.Reader, result interface{}) (*types.PostResponseWithUUID, error) {
	postResp, err := c.performMultipartFormRequestWithFieldsAndResponse(ctx, http.MethodPost, endpoint, fields, fileFieldName, filename, fileContent, 0, result)
	if err != nil {
		return nil, err
	}

	return &types.PostResponseWithUUID{
		Body:         postResp.Body,
		ResourceUUID: postResp.ResourceURI,
	}, nil
}

func (c *Client) PatchMultipartFormWithFieldsAndResponse(ctx context.Context, endpoint string, fields map[string]string, fileFieldName string, filename string, fileContent io.Reader, result interface{}) (*types.PostResponse, error) {
	return c.performMultipartFormRequestWithFieldsAndResponse(ctx, http.MethodPatch, endpoint, fields, fileFieldName, filename, fileContent, 0, result)
}

// PostMultipartFormWithTimeout performs a POST request with multipart form data using a per-request timeout.
// A timeout of zero uses the HTTP client's default timeout.
func (c *Client) PostMultipartFormWithTimeout(ctx context.Context, endpoint string, fields map[string]string, fileFieldName string, filename string, fileContent io.Reader, timeout time.Duration, result interface{}) (*types.PostResponse, error) {
	return c.performMultipartFormRequestWithFieldsAndResponse(ctx, http.MethodPost, endpoint, fields, fileFieldName, filename, fileContent, timeout, result)
}

func (c *Client) performMultipartFormRequestWithFieldsAndResponse(ctx context.Context, method string, endpoint string, fields map[string]string, fileFieldName string, filename string, fileContent io.Reader, timeout time.Duration, result interface{}) (*types.PostResponse, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	// Add form fields (including empty strings to allow clearing fields)
	for key, value := range fields {
		if err := w.WriteField(key, value); err != nil {
			return nil, fmt.Errorf("failed to write form field %s: %w", key, err)
		}
	}

	// Add file field
	if fileFieldName != "" && filename != "" && fileContent != nil {
		part, err := w.CreateFormFile(fileFieldName, filename)
		if err != nil {
			return nil, fmt.Errorf("failed to create form file: %w", err)
		}
		if _, err = io.Copy(part, fileContent); err != nil {
			return nil, fmt.Errorf("failed to write file content: %w", err)
		}
	}

	// Close multipart writer
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	req := &Request{
		Method:   method,
		Endpoint: endpoint,
		Body:     bytes.NewReader(body.Bytes()),
		Headers: map[string]string{
			"content-type": w.FormDataContentType(),
			"accept":       "application/json",
		},
		Timeout: timeout,
	}

	resp, err := c.DoRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	postResp := &types.PostResponse{
		Body:        resp.Body,
		ResourceURI: resp.Headers.Get("Location"),
	}

	if result != nil {
		if err = unmarshalResponseBodyAuto(resp.Body, result); err != nil {
			return postResp, err
		}
	}

	return postResp, nil
}

func (c *Client) performJSONRequest(ctx context.Context, method string, endpoint string, requestBody interface{}, result interface{}) error {
	req := &Request{
		Method:   method,
		Endpoint: endpoint,
		Body:     requestBody,
	}

	resp, err := c.DoRequest(ctx, req)
	if err != nil {
		return err
	}

	return unmarshalResponseBody(resp.Body, result)
}

func (c *Client) performJSONRequestWithQueryParams(ctx context.Context, method string, endpoint string, requestBody interface{}, queryParams url.Values, result interface{}) error {
	req := &Request{
		Method:      method,
		Endpoint:    endpoint,
		Body:        requestBody,
		QueryParams: queryParams,
	}

	resp, err := c.DoRequest(ctx, req)
	if err != nil {
		return err
	}

	return unmarshalResponseBody(resp.Body, result)
}

func unmarshalResponseBody(body []byte, result interface{}) error {
	if result != nil && len(body) > 0 {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("failed to unmarshal JSON response: %w", err)
		}
	}
	return nil
}

// unmarshalResponseBodyAuto attempts to unmarshal response body as JSON first, then XML if JSON fails
func unmarshalResponseBodyAuto(body []byte, result interface{}) error {
	if result == nil || len(body) == 0 {
		return nil
	}

	// Try JSON first
	if err := json.Unmarshal(body, result); err == nil {
		return nil
	}

	// If JSON fails, try XML
	if err := xml.Unmarshal(body, result); err != nil {
		return fmt.Errorf("failed to unmarshal response as both JSON and XML: %w", err)
	}

	return nil
}

func (c *Client) sleepWithContext(ctx context.Context, duration time.Duration) bool {
	if duration <= 0 {
		return true
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// HttpClient returns the underlying HTTP client used by the SDK client.
// This can be useful for accessing transport configuration or other HTTP client settings.
func (c *Client) HttpClient() *http.Client {
	return c.httpClient
}
