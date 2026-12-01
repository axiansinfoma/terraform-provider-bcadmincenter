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
// of each type in the environment list (soft-deleted environments do not count
// towards the quota) and the database storage used by all environments
// (GET environments/usedstorage).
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
		if e.Status.Is(bcadmin.EnvironmentStatusSoftDeleted) || e.Status.Is(bcadmin.EnvironmentStatusSoftDeleting) {
			continue
		}
		switch {
		case e.Type.Is(bcadmin.EnvironmentTypeProduction):
			out.ProductionEnvironmentsAllocated++
		case e.Type.Is(bcadmin.EnvironmentTypeSandbox):
			out.SandboxEnvironmentsAllocated++
		}
	}
	for _, u := range used {
		// The API reports -1 when it cannot calculate the storage (and, before
		// v2.26, for databases over 2 TB).
		if u.DatabaseStorageInKilobytes < 0 {
			out.StorageUnknownEnvironments++
			continue
		}
		out.StorageAllocatedKB += u.DatabaseStorageInKilobytes
	}
	return out, nil
}
