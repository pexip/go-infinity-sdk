/*
 * SPDX-FileCopyrightText: 2025 Pexip AS
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package config

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/pexip/go-infinity-sdk/v43/options"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func webapp3Revision(id int, revision, version string, core bool) *SoftwareBundleRevision {
	return &SoftwareBundleRevision{
		ID:          id,
		BundleType:  "webapp3",
		Core:        core,
		Revision:    revision,
		Version:     version,
		ResourceURI: fmt.Sprintf("/api/admin/configuration/v1/software_bundle_revision/%d/", id),
	}
}

func TestService_ListSoftwareBundles(t *testing.T) {
	tests := []struct {
		name    string
		opts    *ListOptions
		setup   func(m *mockHTTPClient)
		wantErr bool
	}{
		{
			name: "successful list without options",
			opts: nil,
			setup: func(m *mockHTTPClient) {
				expectedResponse := &SoftwareBundleListResponse{
					Objects: []SoftwareBundle{
						{ID: 2, BundleType: "webapp3", SelectedRevision: webapp3Revision(2, "43-15.0", "15.0.0.86304.0.0", true)},
					},
				}
				m.On("GetJSON", t.Context(), "configuration/v1/software_bundle/", mock.AnythingOfType("*url.Values"), mock.AnythingOfType("*config.SoftwareBundleListResponse")).Return(nil).Run(func(args mock.Arguments) {
					result := args.Get(3).(*SoftwareBundleListResponse)
					*result = *expectedResponse
				})
			},
			wantErr: false,
		},
		{
			name: "successful list with options",
			opts: &ListOptions{
				BaseListOptions: options.BaseListOptions{
					Limit: 5,
				},
				Search: "webapp3",
			},
			setup: func(m *mockHTTPClient) {
				expectedResponse := &SoftwareBundleListResponse{
					Objects: []SoftwareBundle{
						{ID: 2, BundleType: "webapp3", SelectedRevision: webapp3Revision(2, "43-15.0", "15.0.0.86304.0.0", true)},
					},
				}
				m.On("GetJSON", t.Context(), "configuration/v1/software_bundle/", mock.AnythingOfType("*url.Values"), mock.AnythingOfType("*config.SoftwareBundleListResponse")).Return(nil).Run(func(args mock.Arguments) {
					result := args.Get(3).(*SoftwareBundleListResponse)
					*result = *expectedResponse
				})
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newMockHTTPClient()
			tt.setup(client)

			service := New(client)
			result, err := service.ListSoftwareBundles(t.Context(), tt.opts)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			client.AssertExpectations(t)
		})
	}
}

func TestService_GetSoftwareBundle(t *testing.T) {
	client := newMockHTTPClient()
	expectedSoftwareBundle := &SoftwareBundle{
		ID:               2,
		BundleType:       "webapp3",
		SelectedRevision: webapp3Revision(2, "43-15.0", "15.0.0.86304.0.0", true),
		ResourceURI:      "/api/admin/configuration/v1/software_bundle/2/",
	}

	client.On("GetJSON", t.Context(), "configuration/v1/software_bundle/2/", mock.AnythingOfType("*url.Values"), mock.AnythingOfType("*config.SoftwareBundle")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*SoftwareBundle)
		*result = *expectedSoftwareBundle
	})

	service := New(client)
	result, err := service.GetSoftwareBundle(t.Context(), 2)

	assert.NoError(t, err)
	assert.Equal(t, expectedSoftwareBundle, result)
	client.AssertExpectations(t)
}

func TestSoftwareBundle_UnmarshalNestedSelectedRevision(t *testing.T) {
	// Response body as returned by Infinity v43: selected_revision is a nested object, not a URI
	body := `{
		"bundle_type": "webapp3",
		"id": 2,
		"resource_uri": "/api/admin/configuration/v1/software_bundle/2/",
		"selected_revision": {
			"bundle_type": "webapp3",
			"core": true,
			"id": 2,
			"resource_uri": "/api/admin/configuration/v1/software_bundle_revision/2/",
			"revision": "43-15.0",
			"version": "15.0.0.86304.0.0"
		}
	}`

	var bundle SoftwareBundle
	require.NoError(t, json.Unmarshal([]byte(body), &bundle))
	assert.Equal(t, SoftwareBundle{
		ID:               2,
		BundleType:       "webapp3",
		SelectedRevision: webapp3Revision(2, "43-15.0", "15.0.0.86304.0.0", true),
		ResourceURI:      "/api/admin/configuration/v1/software_bundle/2/",
	}, bundle)
}

func TestService_UpdateSoftwareBundle(t *testing.T) {
	client := newMockHTTPClient()

	updateRequest := &SoftwareBundleUpdateRequest{
		SelectedRevision: "/api/admin/configuration/v1/software_bundle_revision/7/",
	}

	client.On("PatchJSON", t.Context(), "configuration/v1/software_bundle/2/", updateRequest, nil).Return(nil)

	service := New(client)
	err := service.UpdateSoftwareBundle(t.Context(), 2, updateRequest)

	assert.NoError(t, err)
	client.AssertExpectations(t)
}

func TestSoftwareBundleUpdateRequest_MarshalsSelectedRevision(t *testing.T) {
	body, err := json.Marshal(&SoftwareBundleUpdateRequest{
		SelectedRevision: "/api/admin/configuration/v1/software_bundle_revision/7/",
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"selected_revision": "/api/admin/configuration/v1/software_bundle_revision/7/"}`, string(body))
}
