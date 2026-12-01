// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package quotas

import (
	"context"
	"net/http"
	"testing"

	"github.com/axiansinfoma/go-bcadmin"
	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

func TestService_GetQuotas(t *testing.T) {
	t.Parallel()
	srv := bcadmintest.NewServer(t)
	srv.HandleJSON(http.MethodGet, "environments/quotas", http.StatusOK, map[string]any{
		"environmentsCount": map[string]int{"production": 3, "sandbox": 10},
		"storageInKilobytes": map[string]int64{
			"default": 83886080, "userLicenses": 10485760, "additionalCapacity": 0, "total": 94371840,
		},
	})
	srv.HandleJSON(http.MethodGet, "environments/usedstorage", http.StatusOK, map[string]any{"value": []map[string]any{
		{"environmentName": "Production", "environmentType": "Production", "databaseStorageInKilobytes": 2097152},
		{"environmentName": "Sandbox", "environmentType": "Sandbox", "databaseStorageInKilobytes": 1048576},
		// -1: the API could not calculate the storage.
		{"environmentName": "Broken", "environmentType": "Sandbox", "databaseStorageInKilobytes": -1},
	}})
	envs := srv.EnableEnvironments()
	envs.Add(bcadmin.Environment{Name: "Production", Type: bcadmin.EnvironmentTypeProduction})
	envs.Add(bcadmin.Environment{Name: "Sandbox", Type: bcadmin.EnvironmentTypeSandbox})
	envs.Add(bcadmin.Environment{Name: "Sandbox2", Type: "sandbox"})
	// Soft-deleted environments do not count towards the quota.
	envs.Add(bcadmin.Environment{Name: "Deleted", Type: bcadmin.EnvironmentTypeProduction, Status: bcadmin.EnvironmentStatusSoftDeleted})
	envs.Add(bcadmin.Environment{Name: "Deleting", Type: bcadmin.EnvironmentTypeSandbox, Status: "softDeleting"})

	got, err := NewService(client.New(srv.NewClient(t), "")).GetQuotas(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := Quotas{
		ProductionEnvironmentsQuota: 3, SandboxEnvironmentsQuota: 10,
		ProductionEnvironmentsAllocated: 1, SandboxEnvironmentsAllocated: 2,
		StorageDefaultKB: 83886080, StorageUserLicensesKB: 10485760, StorageQuotaKB: 94371840,
		StorageAllocatedKB: 3145728, StorageUnknownEnvironments: 1,
	}
	if *got != want {
		t.Errorf("GetQuotas() = %+v, want %+v", *got, want)
	}
}

func TestService_GetQuotasError(t *testing.T) {
	t.Parallel()
	for _, failing := range []string{"environments/quotas", "applications/environments", "environments/usedstorage"} {
		t.Run(failing, func(t *testing.T) {
			t.Parallel()
			srv := bcadmintest.NewServer(t)
			for _, p := range []string{"environments/quotas", "applications/environments", "environments/usedstorage"} {
				if p == failing {
					srv.Handle(http.MethodGet, p, func(w http.ResponseWriter, _ *http.Request) {
						bcadmintest.WriteError(w, http.StatusForbidden, "Forbidden", "not allowed")
					})
					continue
				}
				srv.HandleJSON(http.MethodGet, p, http.StatusOK, map[string]any{"value": []any{}})
			}
			_, err := NewService(client.New(srv.NewClient(t), "")).GetQuotas(context.Background())
			if bcadmin.ErrorCode(err) != "Forbidden" {
				t.Errorf("error = %v, want the API error", err)
			}
		})
	}
}

func TestGigabytes(t *testing.T) {
	t.Parallel()
	for kb, want := range map[int64]int64{0: 0, 1048575: 0, 1048576: 1, 3145727: 2, -1: -1, -1048576: -1, -1048577: -2} {
		if got := gigabytes(kb); got != want {
			t.Errorf("gigabytes(%d) = %d, want %d", kb, got, want)
		}
	}
}
