// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package timezones

import (
	"context"
	"fmt"

	"github.com/axiansinfoma/go-bcadmin"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

// Service handles timezone operations.
type Service struct {
	client *client.Client
}

// NewService creates a new timezones service.
func NewService(c *client.Client) *Service {
	return &Service{client: c}
}

// GetTimeZones returns the time zones that can be used for update windows
// (GET applications/settings/timezones).
func (s *Service) GetTimeZones(ctx context.Context) ([]bcadmin.TimeZone, error) {
	tz, err := s.client.Admin().Applications().TimeZones(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get timezones: %w", err)
	}
	return tz, nil
}
