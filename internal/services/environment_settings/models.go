// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package environmentsettings

import "github.com/axiansinfoma/go-bcadmin"

// UpdateSettings represents the update window configuration for an environment.
type UpdateSettings struct {
	PreferredStartTime    *string `json:"preferredStartTime,omitempty"`    // Start time in HH:mm format (24h)
	PreferredEndTime      *string `json:"preferredEndTime,omitempty"`      // End time in HH:mm format (24h)
	TimeZoneID            *string `json:"timeZoneId,omitempty"`            // Windows time zone identifier
	PreferredStartTimeUTC *string `json:"preferredStartTimeUtc,omitempty"` // UTC timestamp (legacy)
	PreferredEndTimeUTC   *string `json:"preferredEndTimeUtc,omitempty"`   // UTC timestamp (legacy)
}

// AppInsightsKeyRequest represents the request body for setting Application Insights key.
type AppInsightsKeyRequest struct {
	Key string `json:"key"` // Application Insights connection string or instrumentation key
}

// SecurityGroupResponse represents the response for getting a security group.
type SecurityGroupResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

// AccessWithM365LicensesResponse represents the response for getting M365 license access setting.
type AccessWithM365LicensesResponse struct {
	Enabled bool `json:"enabled"`
}

// PartnerAccessResponse represents the response for getting partner access settings.
type PartnerAccessResponse struct {
	Status                  string   `json:"status"`                            // "Disabled", "AllowAllPartnerTenants", or "AllowSelectedPartnerTenants"
	AllowedPartnerTenantIDs []string `json:"allowedPartnerTenantIds,omitempty"` // Only if status is "AllowSelectedPartnerTenants"
}

// PartnerAccessRequest represents the request body for setting partner access settings.
type PartnerAccessRequest struct {
	Status                  string   `json:"status"`                            // "Disabled", "AllowAllPartnerTenants", or "AllowSelectedPartnerTenants"
	AllowedPartnerTenantIDs []string `json:"allowedPartnerTenantIds,omitempty"` // Only if status is "AllowSelectedPartnerTenants"
}

// TimeZone is a time zone that can be used for update windows.
type TimeZone = bcadmin.TimeZone
