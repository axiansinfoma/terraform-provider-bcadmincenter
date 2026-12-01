// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package notificationrecipients

import (
	"context"
	"fmt"
	"strings"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

// Service handles notification recipient operations for the Business Central Admin Center API.
type Service struct {
	client *client.Client
}

// NewService creates a new notification recipients service.
func NewService(c *client.Client) *Service {
	return &Service{
		client: c,
	}
}

// List retrieves all notification recipients.
// The tenant is determined by the client's OAuth token (see client.ForTenant).
func (s *Service) List(ctx context.Context) ([]NotificationRecipient, error) {
	recipients, err := s.client.Admin().Notifications().Recipients(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get notification recipients: %w", err)
	}
	return recipients, nil
}

// Get retrieves a specific notification recipient by ID.
// The tenant is determined by the client's OAuth token (see client.ForTenant).
//
// A recipient that does not exist is reported as (nil, nil), not as an error. Callers
// have to tell "it is gone" apart from "the API call failed": returning an error for
// both made Read drop the resource from state on any transient 503 or timeout, after
// which the next apply created a duplicate recipient and orphaned the original.
func (s *Service) Get(ctx context.Context, id string) (*NotificationRecipient, error) {
	recipients, err := s.List(ctx)
	if err != nil {
		return nil, err
	}

	for i := range recipients {
		if strings.EqualFold(recipients[i].ID, id) {
			return &recipients[i], nil
		}
	}

	return nil, nil
}

// Create creates a new notification recipient. The request creates a
// recipient, so it is not retried on server errors.
// The tenant is determined by the client's OAuth token (see client.ForTenant).
func (s *Service) Create(ctx context.Context, email, name string) (*NotificationRecipient, error) {
	recipient, err := s.client.Admin().Notifications().AddRecipient(ctx, email, name)
	if err != nil {
		return nil, fmt.Errorf("failed to create notification recipient: %w", err)
	}
	return recipient, nil
}

// Delete deletes a notification recipient by ID.
// The tenant is determined by the client's OAuth token (see client.ForTenant).
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.client.Admin().Notifications().RemoveRecipient(ctx, id); err != nil {
		return fmt.Errorf("failed to delete notification recipient: %w", err)
	}
	return nil
}

// GetNotificationSettings retrieves the complete notification settings including all recipients.
// The tenant is determined by the client's OAuth token (see client.ForTenant).
func (s *Service) GetNotificationSettings(ctx context.Context) (*NotificationSettings, error) {
	settings, err := s.client.Admin().Notifications().Settings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get notification settings: %w", err)
	}
	return settings, nil
}
