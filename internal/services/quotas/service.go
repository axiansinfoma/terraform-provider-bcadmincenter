// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package quotas

import (
	"context"
	"fmt"

	"github.com/axiansinfoma/go-bcadmin"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

// Service reads the tenant's quotas.
type Service struct {
	client *client.Client
}

// NewService creates a new quotas service.
func NewService(c *client.Client) *Service {
	return &Service{client: c}
}

// GetQuotas returns the tenant's environment and storage limits
// (GET environments/quotas) and how much of them is in use: the environments
// of each type in the environment list and the database storage used by all
// environments (GET environments/usedstorage).
func (s *Service) GetQuotas(ctx context.Context) (*Quotas, error) {
	admin := s.client.Admin()
	q, err := admin.Tenant().Quotas(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get quotas: %w", err)
	}
	envs, err := admin.Environments().List(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("failed to list environments: %w", err)
	}
	used, err := admin.Tenant().UsedStorage(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get used storage: %w", err)
	}
	out := &Quotas{
		ProductionEnvironmentsQuota: int64(q.EnvironmentsCount.Production),
		SandboxEnvironmentsQuota:    int64(q.EnvironmentsCount.Sandbox),
		StorageDefaultKB:            q.StorageInKilobytes.Default,
		StorageUserLicensesKB:       q.StorageInKilobytes.UserLicenses,
		StorageAdditionalCapacityKB: q.StorageInKilobytes.AdditionalCapacity,
		StorageQuotaKB:              q.StorageInKilobytes.Total,
	}
	for _, e := range envs {
		switch {
		case e.Type.Is(bcadmin.EnvironmentTypeProduction):
			out.ProductionEnvironmentsAllocated++
		case e.Type.Is(bcadmin.EnvironmentTypeSandbox):
			out.SandboxEnvironmentsAllocated++
		}
	}
	for _, u := range used {
		out.StorageAllocatedKB += u.DatabaseStorageInKilobytes
	}
	return out, nil
}
