// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package notificationrecipients

import (
	"github.com/axiansinfoma/go-bcadmin"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NotificationRecipient receives the tenant's notification emails.
type NotificationRecipient = bcadmin.NotificationRecipient

// NotificationSettings are the notification settings of the tenant.
type NotificationSettings = bcadmin.NotificationSettings

// NotificationRecipientResourceModel represents the Terraform resource model.
type NotificationRecipientResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Email       types.String `tfsdk:"email"`
	Name        types.String `tfsdk:"name"`
	AADTenantID types.String `tfsdk:"aad_tenant_id"`
}

// NotificationSettingsDataSourceModel represents the Terraform data source model.
type NotificationSettingsDataSourceModel struct {
	ID          types.String                           `tfsdk:"id"`
	AADTenantID types.String                           `tfsdk:"aad_tenant_id"`
	Recipients  []NotificationRecipientDataSourceModel `tfsdk:"recipients"`
}

// NotificationRecipientDataSourceModel represents a recipient in the data source.
type NotificationRecipientDataSourceModel struct {
	ID    types.String `tfsdk:"id"`
	Email types.String `tfsdk:"email"`
	Name  types.String `tfsdk:"name"`
}
