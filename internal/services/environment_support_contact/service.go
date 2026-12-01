// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package environmentsupportcontact

import (
	"context"
	"fmt"
	"strings"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

// Service handles support contact operations for the Business Central Admin Center API.
type Service struct {
	client *client.Client
}

// NewService creates a new support contact service.
func NewService(c *client.Client) *Service {
	return &Service{
		client: c,
	}
}

// Get retrieves the support contact information for an environment, or nil if
// none is configured.
func (s *Service) Get(ctx context.Context, applicationFamily, environmentName string) (*SupportContact, error) {
	contact, err := s.client.Admin().Support().Contact(ctx, applicationFamily, environmentName)
	if err != nil {
		// No support contact configured.
		if isNotFoundError(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get support contact: %w", err)
	}
	return contact, nil
}

// isNotFoundError checks if an error is a 404 Not Found error.
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	// HTTP 404 is authoritative. The Admin Center also returns not-found *codes* on
	// some non-404 statuses, so both checks are needed.
	if client.IsNotFound(err) {
		return true
	}
	code := client.ErrorCode(err)
	return strings.EqualFold(code, "ResourceNotFound") || strings.EqualFold(code, "EnvironmentNotFound")
}

// Set updates the support contact information for an environment.
func (s *Service) Set(ctx context.Context, applicationFamily, environmentName string, contact *SupportContact) (*SupportContact, error) {
	updated, err := s.client.Admin().Support().SetContact(ctx, applicationFamily, environmentName, *contact)
	if err != nil {
		return nil, fmt.Errorf("failed to set support contact: %w", err)
	}
	return updated, nil
}
