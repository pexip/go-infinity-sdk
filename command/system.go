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
)

// CreateSnapshot creates a system diagnostic snapshot
func (s *Service) CreateSnapshot(ctx context.Context, req *SnapshotRequest) (*CommandResponse, error) {
	endpoint := "command/v1/snapshot/"

	var result CommandResponse
	err := s.client.PostJSON(ctx, endpoint, req, &result)
	return &result, err
}

// CreateSnapshotSimple creates a basic snapshot with default options
func (s *Service) CreateSnapshotSimple(ctx context.Context) (*CommandResponse, error) {
	req := &SnapshotRequest{}
	return s.CreateSnapshot(ctx, req)
}

// ImportCertificates imports SSL/TLS certificates
func (s *Service) ImportCertificates(ctx context.Context, bundle, privateKeyPassphrase string) (*CommandResponse, error) {
	endpoint := "command/v1/certificates/import/"

	req := &CertificatesImportRequest{
		Bundle:               bundle,
		PrivateKeyPassphrase: privateKeyPassphrase,
	}

	var result CommandResponse
	err := s.client.PostJSON(ctx, endpoint, req, &result)
	return &result, err
}

// UploadSoftwareBundle uploads a software bundle package (multipart field "package").
// Infinity accepts the upload with 202 Accepted and processes it asynchronously; the resulting
// revision appears in configuration/v1/software_bundle_revision/. Uploading the same bundle
// again replaces the existing revision with a new one (new ID).
// A timeout of zero uses the HTTP client's default timeout, which may be too short for large bundles.
func (s *Service) UploadSoftwareBundle(ctx context.Context, filename string, file io.Reader, timeout time.Duration) error {
	endpoint := "command/v1/platform/software_bundle/"

	_, err := s.client.PostMultipartFormWithTimeout(ctx, endpoint, nil, "package", filename, file, timeout, nil)
	return err
}

// UpgradeSystem upgrades the system
func (s *Service) UpgradeSystem(ctx context.Context, packageName string) (*CommandResponse, error) {
	endpoint := "command/v1/upgrade/"

	req := &UpgradeRequest{
		Package: packageName,
	}

	var result CommandResponse
	err := s.client.PostJSON(ctx, endpoint, req, &result)
	return &result, err
}

// StartCloudNode starts a cloud node instance
func (s *Service) StartCloudNode(ctx context.Context, instanceID string) (*CommandResponse, error) {
	endpoint := "command/v1/cloudnode/start/"

	req := &StartCloudNodeRequest{
		InstanceID: instanceID,
	}

	var result CommandResponse
	err := s.client.PostJSON(ctx, endpoint, req, &result)
	return &result, err
}

// Sync performs system synchronization
func (s *Service) Sync(ctx context.Context, conferenceSyncTemplateID string) (*CommandResponse, error) {
	endpoint := "command/v1/sync/"

	req := &SyncRequest{
		ConferenceSyncTemplateID: conferenceSyncTemplateID,
	}

	var result CommandResponse
	err := s.client.PostJSON(ctx, endpoint, req, &result)
	return &result, err
}
