/*
 * SPDX-FileCopyrightText: 2025 Pexip AS
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package command

import (
	"strings"
	"testing"
	"time"

	"github.com/pexip/go-infinity-sdk/v43/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_CreateSnapshot(t *testing.T) {
	client := newMockHTTPClient()

	includeDiagnostics := true
	expectedRequest := &SnapshotRequest{
		Limit:                    intPtr(100),
		IncludeDiagnosticMetrics: &includeDiagnostics,
		Request:                  boolPtr(false),
	}

	expectedResponse := &CommandResponse{
		Status:  "success",
		Message: "Snapshot created successfully",
	}

	client.On("PostJSON", t.Context(), "command/v1/snapshot/", expectedRequest, mock.AnythingOfType("*command.CommandResponse")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*CommandResponse)
		*result = *expectedResponse
	})

	service := New(client)
	result, err := service.CreateSnapshot(t.Context(), expectedRequest)

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	client.AssertExpectations(t)
}

func TestService_CreateSnapshotSimple(t *testing.T) {
	client := newMockHTTPClient()

	expectedResponse := &CommandResponse{
		Status:  "success",
		Message: "Snapshot created successfully",
	}

	client.On("PostJSON", t.Context(), "command/v1/snapshot/", mock.AnythingOfType("*command.SnapshotRequest"), mock.AnythingOfType("*command.CommandResponse")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*CommandResponse)
		*result = *expectedResponse
	})

	service := New(client)
	result, err := service.CreateSnapshotSimple(t.Context())

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	client.AssertExpectations(t)
}

func TestService_ImportCertificates(t *testing.T) {
	client := newMockHTTPClient()

	expectedRequest := &CertificatesImportRequest{
		Bundle:               "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----",
		PrivateKeyPassphrase: "cert-passphrase",
	}

	expectedResponse := &CommandResponse{
		Status:  "success",
		Message: "Certificates imported successfully",
	}

	client.On("PostJSON", t.Context(), "command/v1/certificates/import/", expectedRequest, mock.AnythingOfType("*command.CommandResponse")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*CommandResponse)
		*result = *expectedResponse
	})

	service := New(client)
	result, err := service.ImportCertificates(t.Context(), "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----", "cert-passphrase")

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	client.AssertExpectations(t)
}

func TestService_UploadSoftwareBundle(t *testing.T) {
	client := newMockHTTPClient()
	file := strings.NewReader("bundle-content")

	client.On("PostMultipartFormWithTimeout", t.Context(), "command/v1/platform/software_bundle/", map[string]string(nil), "package", "webapp3.bundle", file, 10*time.Minute, nil).Return(&types.PostResponse{}, nil)

	service := New(client)
	err := service.UploadSoftwareBundle(t.Context(), "webapp3.bundle", file, 10*time.Minute)

	assert.NoError(t, err)
	client.AssertExpectations(t)
}

func TestService_UploadSoftwareBundle_Error(t *testing.T) {
	client := newMockHTTPClient()
	file := strings.NewReader("bundle-content")

	client.On("PostMultipartFormWithTimeout", t.Context(), "command/v1/platform/software_bundle/", map[string]string(nil), "package", "webapp3.bundle", file, time.Duration(0), nil).Return(nil, assert.AnError)

	service := New(client)
	err := service.UploadSoftwareBundle(t.Context(), "webapp3.bundle", file, 0)

	assert.ErrorIs(t, err, assert.AnError)
	client.AssertExpectations(t)
}

func TestService_UpgradeSystem(t *testing.T) {
	client := newMockHTTPClient()

	expectedRequest := &UpgradeRequest{
		Package: "upgrade-package.zip",
	}

	expectedResponse := &CommandResponse{
		Status:  "success",
		Message: "System upgrade initiated",
	}

	client.On("PostJSON", t.Context(), "command/v1/upgrade/", expectedRequest, mock.AnythingOfType("*command.CommandResponse")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*CommandResponse)
		*result = *expectedResponse
	})

	service := New(client)
	result, err := service.UpgradeSystem(t.Context(), "upgrade-package.zip")

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	client.AssertExpectations(t)
}

func TestService_StartCloudNode(t *testing.T) {
	client := newMockHTTPClient()

	expectedRequest := &StartCloudNodeRequest{
		InstanceID: "cloud-instance-123",
	}

	expectedResponse := &CommandResponse{
		Status:  "success",
		Message: "Cloud node started successfully",
	}

	client.On("PostJSON", t.Context(), "command/v1/cloudnode/start/", expectedRequest, mock.AnythingOfType("*command.CommandResponse")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*CommandResponse)
		*result = *expectedResponse
	})

	service := New(client)
	result, err := service.StartCloudNode(t.Context(), "cloud-instance-123")

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	client.AssertExpectations(t)
}

func TestService_Sync(t *testing.T) {
	client := newMockHTTPClient()

	expectedRequest := &SyncRequest{
		ConferenceSyncTemplateID: "sync-template-456",
	}

	expectedResponse := &CommandResponse{
		Status:  "success",
		Message: "Sync completed successfully",
	}

	client.On("PostJSON", t.Context(), "command/v1/sync/", expectedRequest, mock.AnythingOfType("*command.CommandResponse")).Return(nil).Run(func(args mock.Arguments) {
		result := args.Get(3).(*CommandResponse)
		*result = *expectedResponse
	})

	service := New(client)
	result, err := service.Sync(t.Context(), "sync-template-456")

	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, result)
	client.AssertExpectations(t)
}
