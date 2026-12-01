// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package environmentsettings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/axiansinfoma/go-bcadmin"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

// Service handles environment settings operations for the Business Central Admin Center API.
type Service struct {
	client *client.Client
}

// NewService creates a new environment settings service.
func NewService(c *client.Client) *Service {
	return &Service{
		client: c,
	}
}

// settings returns the go-bcadmin settings service of the environment.
func (s *Service) settings(applicationFamily, environmentName string) *bcadmin.SettingsService {
	return s.client.Admin().Settings(applicationFamily, environmentName)
}

// GetUpdateSettings retrieves the update window settings for an environment. It
// returns nil for a response without content and an UpdateSettings without values
// for a null body, which the API documents for an environment without a window.
//
// go-bcadmin returns nil for both, so this GET goes through the raw request method.
func (s *Service) GetUpdateSettings(ctx context.Context, applicationFamily, environmentName string) (*UpdateSettings, error) {
	if err := requireNames(applicationFamily, environmentName); err != nil {
		return nil, err
	}
	var raw json.RawMessage
	path := client.BuildPath("applications", applicationFamily, "environments", environmentName, "settings", "upgrade")
	if err := s.client.Admin().Do(ctx, http.MethodGet, path, nil, &raw); err != nil {
		return nil, fmt.Errorf("failed to get update settings: %w", err)
	}
	switch strings.TrimSpace(string(raw)) {
	case "":
		return nil, nil
	case "null":
		return &UpdateSettings{}, nil
	}
	// The UTC times stay strings, as the resource does not use them; a format
	// go-bcadmin could not parse must not fail the read.
	var settings UpdateSettings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, fmt.Errorf("failed to decode update settings: %w", err)
	}
	return &settings, nil
}

// requireNames checks the application family and environment name of a raw
// request like go-bcadmin's own methods do: they must not be blank or contain
// "/", "\" or control characters.
func requireNames(applicationFamily, environmentName string) error {
	for _, name := range []string{applicationFamily, environmentName} {
		if strings.TrimSpace(name) == "" {
			return errors.New("application family and environment name are required")
		}
		if strings.ContainsAny(name, "/\\") || strings.ContainsFunc(name, unicode.IsControl) {
			return fmt.Errorf("invalid application family or environment name %q", name)
		}
	}
	return nil
}

// SetUpdateSettings configures the update window for an environment: either the local
// start, end and time zone, or the UTC start and end (RFC 3339). It returns the window
// the service stored, or the requested one when the service answers without a body.
func (s *Service) SetUpdateSettings(ctx context.Context, applicationFamily, environmentName string, settings *UpdateSettings) (*UpdateSettings, error) {
	opts := bcadmin.SetUpdateWindowOptions{
		Start:      deref(settings.PreferredStartTime),
		End:        deref(settings.PreferredEndTime),
		TimeZoneID: deref(settings.TimeZoneID),
	}
	var err error
	if opts.StartUTC, err = parseUTC(settings.PreferredStartTimeUTC); err != nil {
		return nil, fmt.Errorf("invalid preferred start time (UTC): %w", err)
	}
	if opts.EndUTC, err = parseUTC(settings.PreferredEndTimeUTC); err != nil {
		return nil, fmt.Errorf("invalid preferred end time (UTC): %w", err)
	}
	w, err := s.settings(applicationFamily, environmentName).SetUpdateWindow(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to set update settings: %w", err)
	}
	if w.PreferredStartTime == "" && w.PreferredEndTime == "" && w.TimeZoneID == "" &&
		w.PreferredStartTimeUTC == nil && w.PreferredEndTimeUTC == nil {
		// No content: the write succeeded, echo back what was requested.
		return settings, nil
	}
	return fromUpdateWindow(w), nil
}

// fromUpdateWindow converts a go-bcadmin update window; empty fields become nil.
func fromUpdateWindow(w *bcadmin.UpdateWindow) *UpdateSettings {
	out := &UpdateSettings{
		PreferredStartTime: ptr(w.PreferredStartTime),
		PreferredEndTime:   ptr(w.PreferredEndTime),
		TimeZoneID:         ptr(w.TimeZoneID),
	}
	if w.PreferredStartTimeUTC != nil && !w.PreferredStartTimeUTC.IsZero() {
		out.PreferredStartTimeUTC = ptr(w.PreferredStartTimeUTC.UTC().Format(time.RFC3339))
	}
	if w.PreferredEndTimeUTC != nil && !w.PreferredEndTimeUTC.IsZero() {
		out.PreferredEndTimeUTC = ptr(w.PreferredEndTimeUTC.UTC().Format(time.RFC3339))
	}
	return out
}

// GetTimeZones retrieves the list of available time zones for update settings.
func (s *Service) GetTimeZones(ctx context.Context) ([]TimeZone, error) {
	zones, err := s.client.Admin().Applications().TimeZones(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get time zones: %w", err)
	}
	return zones, nil
}

// SetAppInsightsKey sets the Application Insights connection string for an environment.
// Note: This triggers an automatic environment restart.
//
// An empty (or blank) key is sent as "" to remove the setting. go-bcadmin requires a key, and the
// API documentation does not describe removing it, so that request goes through the
// raw request method.
func (s *Service) SetAppInsightsKey(ctx context.Context, applicationFamily, environmentName, key string) error {
	if strings.TrimSpace(key) != "" {
		if err := s.settings(applicationFamily, environmentName).SetAppInsightsKey(ctx, key); err != nil {
			return fmt.Errorf("failed to set Application Insights key: %w", err)
		}
		return nil
	}
	if err := requireNames(applicationFamily, environmentName); err != nil {
		return err
	}
	path := client.BuildPath("applications", applicationFamily, "environments", environmentName, "settings", "appinsightskey")
	if err := s.client.Admin().Do(ctx, http.MethodPost, path, AppInsightsKeyRequest{Key: ""}, nil); err != nil {
		return fmt.Errorf("failed to clear Application Insights key: %w", err)
	}
	return nil
}

// GetSecurityGroup retrieves the Microsoft Entra security group assigned to an
// environment, or nil if none is configured.
func (s *Service) GetSecurityGroup(ctx context.Context, applicationFamily, environmentName string) (*SecurityGroupResponse, error) {
	g, err := s.settings(applicationFamily, environmentName).SecurityGroup(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get security group: %w", err)
	}
	if g == nil {
		return nil, nil
	}
	return &SecurityGroupResponse{ID: g.ID, DisplayName: g.DisplayName}, nil
}

// SetSecurityGroup assigns a Microsoft Entra security group to an environment.
func (s *Service) SetSecurityGroup(ctx context.Context, applicationFamily, environmentName, groupID string) error {
	if err := s.settings(applicationFamily, environmentName).SetSecurityGroup(ctx, groupID); err != nil {
		return fmt.Errorf("failed to set security group: %w", err)
	}
	return nil
}

// ClearSecurityGroup removes the Microsoft Entra security group from an environment.
func (s *Service) ClearSecurityGroup(ctx context.Context, applicationFamily, environmentName string) error {
	if err := s.settings(applicationFamily, environmentName).ClearSecurityGroup(ctx); err != nil {
		return fmt.Errorf("failed to clear security group: %w", err)
	}
	return nil
}

// GetAccessWithM365Licenses retrieves whether M365 license access is enabled.
// Returns nil if the setting is not available on the environment (404 or code
// ResourceNotFound) or not configured (no content).
//
// go-bcadmin returns a plain bool, which cannot tell "no content" from false, so
// this GET goes through the raw request method.
func (s *Service) GetAccessWithM365Licenses(ctx context.Context, applicationFamily, environmentName string) (*AccessWithM365LicensesResponse, error) {
	if err := requireNames(applicationFamily, environmentName); err != nil {
		return nil, err
	}
	var raw json.RawMessage
	path := client.BuildPath("applications", applicationFamily, "environments", environmentName, "settings", "accesswithm365licenses")
	err := s.client.Admin().Do(ctx, http.MethodGet, path, nil, &raw)
	if err != nil {
		// The API does not always return the documented {code, message} envelope, so
		// the status counts as well as the code.
		if client.IsNotFound(err) || client.ErrorCode(err) == "ResourceNotFound" {
			return nil, nil // Feature not available.
		}
		return nil, fmt.Errorf("failed to get M365 license access setting: %w", err)
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, nil // No content: not configured.
	}
	var setting AccessWithM365LicensesResponse
	if err := json.Unmarshal(raw, &setting); err != nil {
		return nil, fmt.Errorf("failed to decode M365 license access setting: %w", err)
	}
	return &setting, nil
}

// SetAccessWithM365Licenses enables or disables M365 license access.
func (s *Service) SetAccessWithM365Licenses(ctx context.Context, applicationFamily, environmentName string, enabled bool) error {
	if err := s.settings(applicationFamily, environmentName).SetAccessWithM365Licenses(ctx, enabled); err != nil {
		return fmt.Errorf("failed to set M365 license access: %w", err)
	}
	return nil
}

// SetAppUpdateCadence configures how frequently AppSource apps are updated.
func (s *Service) SetAppUpdateCadence(ctx context.Context, applicationFamily, environmentName, cadence string) error {
	if err := s.settings(applicationFamily, environmentName).SetAppSourceUpdateCadence(ctx, bcadmin.AppSourceUpdateCadence(cadence)); err != nil {
		return fmt.Errorf("failed to set app update cadence: %w", err)
	}
	return nil
}

// GetPartnerAccess retrieves partner access settings for an environment.
func (s *Service) GetPartnerAccess(ctx context.Context, applicationFamily, environmentName string) (*PartnerAccessResponse, error) {
	a, err := s.settings(applicationFamily, environmentName).PartnerAccess(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get partner access settings: %w", err)
	}
	return &PartnerAccessResponse{Status: string(a.Status), AllowedPartnerTenantIDs: a.AllowedPartnerTenantIDs}, nil
}

// SetPartnerAccess configures partner access settings for an environment.
func (s *Service) SetPartnerAccess(ctx context.Context, applicationFamily, environmentName string, settings *PartnerAccessRequest) error {
	access := bcadmin.PartnerAccess{
		Status:                  bcadmin.PartnerAccessStatus(settings.Status),
		AllowedPartnerTenantIDs: settings.AllowedPartnerTenantIDs,
	}
	if err := s.settings(applicationFamily, environmentName).SetPartnerAccess(ctx, access); err != nil {
		return fmt.Errorf("failed to set partner access settings: %w", err)
	}
	return nil
}

// deref returns *p, or "" for nil.
func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ptr returns &v, or nil for "".
func ptr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// parseUTC parses an RFC 3339 time; nil or "" give the zero time.
func parseUTC(p *string) (time.Time, error) {
	if p == nil || *p == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, *p)
}
