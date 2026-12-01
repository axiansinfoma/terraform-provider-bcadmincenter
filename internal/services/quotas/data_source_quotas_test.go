// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package quotas

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/axiansinfoma/go-bcadmin/bcadmintest"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

func TestQuotasDataSource_Metadata(t *testing.T) {
	d := NewQuotasDataSource()
	req := datasource.MetadataRequest{ProviderTypeName: "bcadmincenter"}
	resp := &datasource.MetadataResponse{}

	d.Metadata(context.Background(), req, resp)

	expected := "bcadmincenter_quotas"
	if resp.TypeName != expected {
		t.Errorf("TypeName = %v, want %v", resp.TypeName, expected)
	}
}

func TestQuotasDataSource_Schema(t *testing.T) {
	d := NewQuotasDataSource()
	req := datasource.SchemaRequest{}
	resp := &datasource.SchemaResponse{}

	d.Schema(context.Background(), req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema() errors: %v", resp.Diagnostics)
	}

	// Verify required attributes exist.
	if _, ok := resp.Schema.Attributes["id"]; !ok {
		t.Error("Schema missing id attribute")
	}

	if _, ok := resp.Schema.Attributes["production_environments_quota"]; !ok {
		t.Error("Schema missing production_environments_quota attribute")
	}

	if _, ok := resp.Schema.Attributes["sandbox_environments_quota"]; !ok {
		t.Error("Schema missing sandbox_environments_quota attribute")
	}

	if _, ok := resp.Schema.Attributes["storage_quota_gb"]; !ok {
		t.Error("Schema missing storage_quota_gb attribute")
	}
}

// TestQuotasDataSource_ReadWarnsAboutUnknownStorage checks that Read warns
// when the API cannot report the used storage of an environment.
func TestQuotasDataSource_ReadWarnsAboutUnknownStorage(t *testing.T) {
	t.Parallel()
	srv := bcadmintest.NewServer(t)
	srv.HandleJSON(http.MethodGet, "environments/quotas", http.StatusOK, map[string]any{
		"environmentsCount":  map[string]int{"production": 1, "sandbox": 3},
		"storageInKilobytes": map[string]int64{"total": 83886080},
	})
	srv.HandleJSON(http.MethodGet, "applications/environments", http.StatusOK, map[string]any{"value": []any{}})
	srv.HandleJSON(http.MethodGet, "environments/usedstorage", http.StatusOK, map[string]any{"value": []map[string]any{
		{"environmentName": "a", "databaseStorageInKilobytes": 1048576},
		{"environmentName": "b", "databaseStorageInKilobytes": -1},
	}})
	ctx := context.Background()
	d := &QuotasDataSource{client: client.New(srv.NewClient(t), "")}
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	resp := &datasource.ReadResponse{State: tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}}
	d.Read(ctx, datasource.ReadRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read() errors: %v", resp.Diagnostics)
	}
	warnings := resp.Diagnostics.Warnings()
	if len(warnings) != 1 || !strings.Contains(warnings[0].Detail(), "1 environment(s)") {
		t.Errorf("warnings = %v, want one about 1 environment", warnings)
	}
	var state QuotasDataSourceModel
	resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
	if state.StorageAllocatedKB.ValueInt64() != 1048576 || state.StorageAvailableGB.ValueInt64() != 79 {
		t.Errorf("state = %+v", state)
	}
}
