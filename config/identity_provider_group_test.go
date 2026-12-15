/*
 * SPDX-FileCopyrightText: 2025 Pexip AS
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package config

import (
	"encoding/json"
	"testing"

	"github.com/pexip/go-infinity-sdk/v42/options"
	"github.com/pexip/go-infinity-sdk/v42/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_ListIdentityProviderGroups(t *testing.T) {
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
				expectedResponse := &IdentityProviderGroupListResponse{
					Objects: []IdentityProviderGroup{
						{
							ID:          1,
							Name:        "admin-group",
							Description: "Administrator identity provider group",
							IdentityProvider: []IdentityProvider{
								{ID: 1, Name: "idp-1", ResourceURI: "/api/admin/configuration/v1/identity_provider/1/"},
								{ID: 2, Name: "idp-2", ResourceURI: "/api/admin/configuration/v1/identity_provider/2/"},
							},
						},
						{
							ID:          2,
							Name:        "user-group",
							Description: "Standard user identity provider group",
							IdentityProvider: []IdentityProvider{
								{ID: 3, Name: "idp-3", ResourceURI: "/api/admin/configuration/v1/identity_provider/3/"},
							},
						},
					},
				}
				m.On("GetJSON", t.Context(), "configuration/v1/identity_provider_group/", mock.AnythingOfType("*url.Values"), mock.AnythingOfType("*config.IdentityProviderGroupListResponse")).Return(nil).Run(func(args mock.Arguments) {
					result := args.Get(3).(*IdentityProviderGroupListResponse)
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
				Search: "admin",
			},
			setup: func(m *mockHTTPClient) {
				expectedResponse := &IdentityProviderGroupListResponse{
					Objects: []IdentityProviderGroup{
						{
							ID:          1,
							Name:        "admin-group",
							Description: "Administrator identity provider group",
							IdentityProvider: []IdentityProvider{
								{ID: 1, Name: "idp-1", ResourceURI: "/api/admin/configuration/v1/identity_provider/1/"},
								{ID: 2, Name: "idp-2", ResourceURI: "/api/admin/configuration/v1/identity_provider/2/"},
							},
						},
					},
				}
				m.On("GetJSON", t.Context(), "configuration/v1/identity_provider_group/", mock.AnythingOfType("*url.Values"), mock.AnythingOfType("*config.IdentityProviderGroupListResponse")).Return(nil).Run(func(args mock.Arguments) {
					result := args.Get(3).(*IdentityProviderGroupListResponse)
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
			result, err := service.ListIdentityProviderGroups(t.Context(), tt.opts)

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

func TestService_GetIdentityProviderGroup(t *testing.T) {
	client := newMockHTTPClient()
	expectedGroup := &IdentityProviderGroup{
		ID:          1,
		Name:        "test-idp-group",
		Description: "Test identity provider group",
		IdentityProvider: []IdentityProvider{
			{ID: 1, Name: "idp-1", ResourceURI: "/api/admin/configuration/v1/identity_provider/1/"},
			{ID: 2, Name: "idp-2", ResourceURI: "/api/admin/configuration/v1/identity_provider/2/"},
		},
		ResourceURI: "/api/admin/configuration/v1/identity_provider_group/1/",
	}

	client.On("GetJSON", t.Context(), "configuration/v1/identity_provider_group/1/", mock.AnythingOfType("*url.Values"), mock.AnythingOfType("*config.IdentityProviderGroup")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*IdentityProviderGroup)
		*result = *expectedGroup
	})

	service := New(client)
	result, err := service.GetIdentityProviderGroup(t.Context(), 1)

	assert.NoError(t, err)
	assert.Equal(t, expectedGroup, result)
	client.AssertExpectations(t)
}

func TestService_CreateIdentityProviderGroup(t *testing.T) {
	client := newMockHTTPClient()

	createRequest := &IdentityProviderGroupCreateRequest{
		Name:        "new-idp-group",
		Description: "New identity provider group",
		IdentityProvider: []string{
			"/api/admin/configuration/v1/identity_provider/1/",
		},
	}

	expectedResponse := &types.PostResponse{
		Body:        []byte{},
		ResourceURI: "/api/admin/configuration/v1/identity_provider_group/123/",
	}

	client.On("PostWithResponse", t.Context(), "configuration/v1/identity_provider_group/", createRequest, nil).Return(expectedResponse, nil)

	service := New(client)
	result, err := service.CreateIdentityProviderGroup(t.Context(), createRequest)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	client.AssertExpectations(t)
}

func TestService_UpdateIdentityProviderGroup(t *testing.T) {
	client := newMockHTTPClient()

	updateRequest := &IdentityProviderGroupUpdateRequest{
		Name:        "updated-idp-group",
		Description: "Updated identity provider group",
		IdentityProvider: []string{
			"/api/admin/configuration/v1/identity_provider/1/",
			"/api/admin/configuration/v1/identity_provider/3/",
		},
	}

	expectedGroup := &IdentityProviderGroup{
		ID:          1,
		Name:        "updated-idp-group",
		Description: "Updated identity provider group",
		IdentityProvider: []IdentityProvider{
			{ID: 1, Name: "idp-1", ResourceURI: "/api/admin/configuration/v1/identity_provider/1/"},
			{ID: 3, Name: "idp-3", ResourceURI: "/api/admin/configuration/v1/identity_provider/3/"},
		},
		ResourceURI: "/api/admin/configuration/v1/identity_provider_group/1/",
	}

	client.On("PutJSON", t.Context(), "configuration/v1/identity_provider_group/1/", updateRequest, mock.AnythingOfType("*config.IdentityProviderGroup")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*IdentityProviderGroup)
		*result = *expectedGroup
	})

	service := New(client)
	result, err := service.UpdateIdentityProviderGroup(t.Context(), 1, updateRequest)

	assert.NoError(t, err)
	assert.Equal(t, expectedGroup, result)
	client.AssertExpectations(t)
}

func TestService_DeleteIdentityProviderGroup(t *testing.T) {
	client := newMockHTTPClient()

	client.On("DeleteJSON", t.Context(), "configuration/v1/identity_provider_group/1/", mock.Anything).Return(nil)

	service := New(client)
	err := service.DeleteIdentityProviderGroup(t.Context(), 1)

	assert.NoError(t, err)
	client.AssertExpectations(t)
}

func TestIdentityProviderGroup_UnmarshalNestedIdentityProviders(t *testing.T) {
	body := []byte(`{
		"id": 1,
		"name": "test-idp-group",
		"description": "",
		"identity_provider": [
			{
				"id": 7,
				"name": "test-idp",
				"idp_type": "saml",
				"uuid": "988d1247-7997-46e9-a89a-5a148b5c5f29",
				"resource_uri": "/api/admin/configuration/v1/identity_provider/7/"
			}
		],
		"resource_uri": "/api/admin/configuration/v1/identity_provider_group/1/"
	}`)

	var group IdentityProviderGroup
	assert.NoError(t, json.Unmarshal(body, &group))
	assert.Len(t, group.IdentityProvider, 1)
	assert.Equal(t, 7, group.IdentityProvider[0].ID)
	assert.Equal(t, "test-idp", group.IdentityProvider[0].Name)
	assert.Equal(t, "/api/admin/configuration/v1/identity_provider/7/", group.IdentityProvider[0].ResourceURI)
}

func TestIdentityProviderGroupUpdateRequest_MarshalEmptyIdentityProvider(t *testing.T) {
	data, err := json.Marshal(&IdentityProviderGroupUpdateRequest{
		Name:             "test-idp-group",
		IdentityProvider: []string{},
	})
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"identity_provider":[]`)
}
