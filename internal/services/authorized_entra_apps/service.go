// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package authorized_entra_apps

import (
	"context"
	"fmt"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

// Service handles authorized Microsoft Entra apps operations.
type Service struct {
	client *client.Client
}

// NewService creates a new instance of the authorized apps service.
func NewService(c *client.Client) *Service {
	return &Service{
		client: c,
	}
}

// ListAuthorizedApps returns all authorized Microsoft Entra apps for the tenant.
// Note: This endpoint cannot be used when authenticated as an app.
func (s *Service) ListAuthorizedApps(ctx context.Context) ([]AuthorizedApp, error) {
	apps, err := s.client.Admin().AuthorizedApps().List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list authorized apps: %w", err)
	}
	return apps, nil
}

// AuthorizeApp authorizes a Microsoft Entra app to call the Business Central Admin Center API.
// Note: This endpoint cannot be used when authenticated as an app.
// This does not grant admin consent or assign permission sets in environments.
func (s *Service) AuthorizeApp(ctx context.Context, appID string) (*AuthorizedApp, error) {
	app, err := s.client.Admin().AuthorizedApps().Authorize(ctx, appID)
	if err != nil {
		return nil, fmt.Errorf("failed to authorize app: %w", err)
	}
	return app, nil
}

// RemoveAuthorizedApp removes a Microsoft Entra app from the authorized apps list.
// This does not revoke admin consent in Microsoft Entra ID nor remove permission sets in environments.
func (s *Service) RemoveAuthorizedApp(ctx context.Context, appID string) error {
	if err := s.client.Admin().AuthorizedApps().Remove(ctx, appID); err != nil {
		return fmt.Errorf("failed to remove authorized app: %w", err)
	}
	return nil
}

// GetManageableTenants returns a list of tenants where the app is authorized.
// Note: This endpoint can only be used when authenticated as an app.
func (s *Service) GetManageableTenants(ctx context.Context) ([]ManageableTenant, error) {
	tenants, err := s.client.Admin().AuthorizedApps().ManageableTenants(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get manageable tenants: %w", err)
	}
	return tenants, nil
}
