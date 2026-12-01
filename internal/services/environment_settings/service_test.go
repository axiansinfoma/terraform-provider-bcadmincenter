// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package environmentsettings

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

const (
	family      = "BusinessCentral"
	environment = "prod"
	settingsAt  = "applications/{family}/environments/{env}/settings/"
	pathPrefix  = "/admin/v2.29/applications/BusinessCentral/environments/prod/settings/"
)

// newTestService returns a service backed by a fake Admin Center server.
func newTestService(t *testing.T) (*Service, *bcadmintest.Server) {
	t.Helper()
	srv := bcadmintest.NewServer(t)
	return NewService(client.New(srv.NewClient(t), "")), srv
}

// handleError answers method on the settings endpoint name with an API error.
func handleError(srv *bcadmintest.Server, method, name string, status int, code string) {
	srv.Handle(method, settingsAt+name, func(w http.ResponseWriter, _ *http.Request) {
		if code == "" {
			w.WriteHeader(status)
			return
		}
		bcadmintest.WriteError(w, status, code, "failed")
	})
}

// lastCall returns the method, path and decoded JSON body of the last request.
func lastCall(t *testing.T, srv *bcadmintest.Server) (string, map[string]any) {
	t.Helper()
	r, ok := srv.LastRequest()
	if !ok {
		t.Fatal("no request")
	}
	var body map[string]any
	if len(r.Body) > 0 {
		if err := json.Unmarshal(r.Body, &body); err != nil {
			t.Fatal(err)
		}
	}
	return r.Method + " " + r.Path, body
}

func str(s string) *string { return &s }

func TestService_GetUpdateSettings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodGet, settingsAt+"upgrade", http.StatusOK, map[string]any{
		"preferredStartTime": "22:00", "preferredEndTime": "06:00", "timeZoneId": "W. Europe Standard Time",
		"preferredStartTimeUtc": "2026-12-01T21:00:00Z", "preferredEndTimeUtc": "2026-12-02T05:00:00Z",
	})
	got, err := svc.GetUpdateSettings(ctx, family, environment)
	if err != nil {
		t.Fatal(err)
	}
	want := &UpdateSettings{
		PreferredStartTime: str("22:00"), PreferredEndTime: str("06:00"), TimeZoneID: str("W. Europe Standard Time"),
		PreferredStartTimeUTC: str("2026-12-01T21:00:00Z"), PreferredEndTimeUTC: str("2026-12-02T05:00:00Z"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetUpdateSettings() = %+v, want %+v", got, want)
	}

	// No content: no update window.
	empty, esrv := newTestService(t)
	handleError(esrv, http.MethodGet, "upgrade", http.StatusNoContent, "")
	if got, err := empty.GetUpdateSettings(ctx, family, environment); err != nil || got != nil {
		t.Errorf("GetUpdateSettings() on 204 = %+v, %v; want nil, nil", got, err)
	}

	// A null body (documented for an environment without a window) reads as a
	// window without values, so a refresh clears the window from state.
	null, nsrv := newTestService(t)
	nsrv.Handle(http.MethodGet, settingsAt+"upgrade", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("null"))
	})
	if got, err := null.GetUpdateSettings(ctx, family, environment); err != nil || got == nil || *got != (UpdateSettings{}) {
		t.Errorf("GetUpdateSettings() on null = %+v, %v; want an empty window", got, err)
	}
	for _, name := range []string{" ", "a/b", `a\b`, "a\nb"} {
		if _, err := null.GetUpdateSettings(ctx, family, name); err == nil {
			t.Errorf("environment name %q: no error", name)
		}
	}

	// UTC times the resource does not use stay strings, so an unusual format does
	// not fail the read.
	odd, osrv := newTestService(t)
	osrv.HandleJSON(http.MethodGet, settingsAt+"upgrade", http.StatusOK, map[string]any{
		"preferredStartTime": "22:00", "preferredEndTime": "06:00", "timeZoneId": "UTC", "preferredStartTimeUtc": "12/01/2026 22:00:00",
	})
	if got, err := odd.GetUpdateSettings(ctx, family, environment); err != nil || *got.PreferredStartTime != "22:00" || *got.PreferredStartTimeUTC != "12/01/2026 22:00:00" {
		t.Errorf("GetUpdateSettings() with an unusual UTC time = %+v, %v", got, err)
	}

	missing, msrv := newTestService(t)
	handleError(msrv, http.MethodGet, "upgrade", http.StatusNotFound, "EnvironmentNotFound")
	if _, err := missing.GetUpdateSettings(ctx, family, environment); !client.IsNotFound(err) {
		t.Errorf("error = %v, want not found", err)
	}
}

func TestService_SetUpdateSettings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	request := &UpdateSettings{PreferredStartTime: str("22:00"), PreferredEndTime: str("06:00"), TimeZoneID: str("UTC")}

	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodPut, settingsAt+"upgrade", http.StatusOK,
		map[string]any{"preferredStartTime": "22:00", "preferredEndTime": "06:00", "timeZoneId": "UTC"})
	got, err := svc.SetUpdateSettings(ctx, family, environment, request)
	if err != nil || *got.PreferredStartTime != "22:00" || *got.TimeZoneID != "UTC" {
		t.Fatalf("SetUpdateSettings() = %+v, %v", got, err)
	}
	call, body := lastCall(t, srv)
	if want := map[string]any{"preferredStartTime": "22:00", "preferredEndTime": "06:00", "timeZoneId": "UTC"}; call != "PUT "+pathPrefix+"upgrade" || !reflect.DeepEqual(body, want) {
		t.Errorf("request = %s %v, want PUT %v", call, body, want)
	}

	// No content: the write succeeded; the requested window is echoed back.
	empty, esrv := newTestService(t)
	handleError(esrv, http.MethodPut, "upgrade", http.StatusNoContent, "")
	if got, err := empty.SetUpdateSettings(ctx, family, environment, request); err != nil || got != request {
		t.Errorf("SetUpdateSettings() on 204 = %+v, %v; want the request", got, err)
	}

	invalid, isrv := newTestService(t)
	handleError(isrv, http.MethodPut, "upgrade", http.StatusBadRequest, "invalidRange")
	if _, err := invalid.SetUpdateSettings(ctx, family, environment, request); client.ErrorCode(err) != "invalidRange" {
		t.Errorf("error = %v, want invalidRange", err)
	}

	// The UTC form sends RFC 3339 times.
	utc, usrv := newTestService(t)
	usrv.HandleJSON(http.MethodPut, settingsAt+"upgrade", http.StatusOK, map[string]any{})
	if _, err := utc.SetUpdateSettings(ctx, family, environment, &UpdateSettings{
		PreferredStartTimeUTC: str("2026-12-01T21:00:00Z"), PreferredEndTimeUTC: str("2026-12-02T05:00:00Z"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, body := lastCall(t, usrv); body["preferredStartTimeUtc"] != "2026-12-01T21:00:00Z" || body["preferredEndTimeUtc"] != "2026-12-02T05:00:00Z" {
		t.Errorf("UTC body = %v", body)
	}
	if _, err := utc.SetUpdateSettings(ctx, family, environment, &UpdateSettings{PreferredStartTimeUTC: str("tonight"), PreferredEndTimeUTC: str("2026-12-02T05:00:00Z")}); err == nil {
		t.Error("invalid UTC time: no error")
	}
}

func TestService_SecurityGroup(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodGet, settingsAt+"securitygroupaccess", http.StatusOK, map[string]any{"id": "00000000-0000-0000-0000-000000000e01", "displayName": "BC Users"})
	got, err := svc.GetSecurityGroup(ctx, family, environment)
	if err != nil || got == nil || got.ID != "00000000-0000-0000-0000-000000000e01" || got.DisplayName != "BC Users" {
		t.Errorf("GetSecurityGroup() = %+v, %v", got, err)
	}

	empty, esrv := newTestService(t)
	handleError(esrv, http.MethodGet, "securitygroupaccess", http.StatusNoContent, "")
	if got, err := empty.GetSecurityGroup(ctx, family, environment); err != nil || got != nil {
		t.Errorf("GetSecurityGroup() on 204 = %+v, %v; want nil, nil", got, err)
	}

	srv.HandleJSON(http.MethodPost, settingsAt+"securitygroupaccess", http.StatusOK, nil)
	if err := svc.SetSecurityGroup(ctx, family, environment, "00000000-0000-0000-0000-000000000e01"); err != nil {
		t.Fatal(err)
	}
	// The documented body key is capitalized.
	if call, body := lastCall(t, srv); call != "POST "+pathPrefix+"securitygroupaccess" || body["Value"] != "00000000-0000-0000-0000-000000000e01" {
		t.Errorf("request = %s %v", call, body)
	}

	srv.Handle(http.MethodDelete, settingsAt+"securitygroupaccess", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	if err := svc.ClearSecurityGroup(ctx, family, environment); err != nil {
		t.Fatal(err)
	}
	if call, _ := lastCall(t, srv); call != "DELETE "+pathPrefix+"securitygroupaccess" {
		t.Errorf("request = %s", call)
	}
}

func TestService_SetAppInsightsKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodPost, settingsAt+"appinsightskey", http.StatusOK, nil)

	if err := svc.SetAppInsightsKey(ctx, family, environment, "InstrumentationKey=00000000-0000-0000-0000-000000000e02"); err != nil {
		t.Fatal(err)
	}
	if call, body := lastCall(t, srv); call != "POST "+pathPrefix+"appinsightskey" || body["key"] != "InstrumentationKey=00000000-0000-0000-0000-000000000e02" {
		t.Errorf("request = %s %v", call, body)
	}
	// An empty key is sent to remove the setting.
	if err := svc.SetAppInsightsKey(ctx, family, environment, ""); err != nil {
		t.Fatal(err)
	}
	if call, body := lastCall(t, srv); call != "POST "+pathPrefix+"appinsightskey" || !reflect.DeepEqual(body, map[string]any{"key": ""}) {
		t.Errorf("request = %s %v", call, body)
	}

	// A blank key also removes the setting.
	if err := svc.SetAppInsightsKey(ctx, family, environment, "  "); err != nil {
		t.Fatal(err)
	}
	if _, body := lastCall(t, srv); !reflect.DeepEqual(body, map[string]any{"key": ""}) {
		t.Errorf("blank key body = %v", body)
	}
	n := len(srv.Requests())
	if err := svc.SetAppInsightsKey(ctx, "", environment, ""); err == nil {
		t.Error("empty family: no error")
	}
	if err := svc.SetAppInsightsKey(ctx, family, " ", ""); err == nil {
		t.Error("blank environment: no error")
	}
	if got := len(srv.Requests()); got != n {
		t.Errorf("invalid names sent %d requests", got-n)
	}

	inactive, isrv := newTestService(t)
	handleError(isrv, http.MethodPost, "appinsightskey", http.StatusBadRequest, "EnvironmentNotActive")
	if err := inactive.SetAppInsightsKey(ctx, family, environment, "key"); client.ErrorCode(err) != "EnvironmentNotActive" {
		t.Errorf("error = %v", err)
	}
	if err := inactive.SetAppInsightsKey(ctx, family, environment, ""); client.ErrorCode(err) != "EnvironmentNotActive" {
		t.Errorf("clear error = %v", err)
	}
}

func TestService_AccessWithM365Licenses(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, enabled := range []bool{true, false} {
		svc, srv := newTestService(t)
		srv.HandleJSON(http.MethodGet, settingsAt+"accesswithm365licenses", http.StatusOK, map[string]any{"enabled": enabled})
		got, err := svc.GetAccessWithM365Licenses(ctx, family, environment)
		if err != nil || got == nil || got.Enabled != enabled {
			t.Errorf("GetAccessWithM365Licenses() = %+v, %v; want enabled %v", got, err, enabled)
		}
	}

	// The setting is not available on the environment.
	for name, tc := range map[string]struct {
		status int
		code   string
	}{
		"bare 404":           {http.StatusNotFound, ""},
		"resource not found": {http.StatusBadRequest, "ResourceNotFound"},
	} {
		svc, srv := newTestService(t)
		handleError(srv, http.MethodGet, "accesswithm365licenses", tc.status, tc.code)
		if got, err := svc.GetAccessWithM365Licenses(ctx, family, environment); err != nil || got != nil {
			t.Errorf("%s: GetAccessWithM365Licenses() = %+v, %v; want nil, nil", name, got, err)
		}
	}
	// No content: the setting is not configured.
	empty, esrv := newTestService(t)
	handleError(esrv, http.MethodGet, "accesswithm365licenses", http.StatusNoContent, "")
	if got, err := empty.GetAccessWithM365Licenses(ctx, family, environment); err != nil || got != nil {
		t.Errorf("GetAccessWithM365Licenses() on 204 = %+v, %v; want nil, nil", got, err)
	}
	if call, _ := lastCall(t, esrv); call != "GET "+pathPrefix+"accesswithm365licenses" {
		t.Errorf("request = %s", call)
	}

	// A null body reads as disabled, as a JSON null decoded into the setting did.
	null, nsrv := newTestService(t)
	nsrv.Handle(http.MethodGet, settingsAt+"accesswithm365licenses", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("null"))
	})
	if got, err := null.GetAccessWithM365Licenses(ctx, family, environment); err != nil || got == nil || got.Enabled {
		t.Errorf("GetAccessWithM365Licenses() on null = %+v, %v; want disabled", got, err)
	}

	failing, fsrv := newTestService(t)
	handleError(fsrv, http.MethodGet, "accesswithm365licenses", http.StatusInternalServerError, "Unknown")
	if _, err := failing.GetAccessWithM365Licenses(ctx, family, environment); client.ErrorCode(err) != "Unknown" {
		t.Errorf("error = %v, want the API error", err)
	}

	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodPost, settingsAt+"accesswithm365licenses", http.StatusOK, nil)
	if err := svc.SetAccessWithM365Licenses(ctx, family, environment, false); err != nil {
		t.Fatal(err)
	}
	if call, body := lastCall(t, srv); call != "POST "+pathPrefix+"accesswithm365licenses" || !reflect.DeepEqual(body, map[string]any{"enabled": false}) {
		t.Errorf("request = %s %v", call, body)
	}
}

func TestService_AppUpdateCadenceAndPartnerAccess(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodPut, settingsAt+"{name}", http.StatusOK, nil)
	srv.HandleJSON(http.MethodGet, settingsAt+"partneraccess", http.StatusOK,
		map[string]any{"status": "AllowSelectedPartnerTenants", "allowedPartnerTenantIds": []string{"00000000-0000-0000-0000-000000000002"}})

	if err := svc.SetAppUpdateCadence(ctx, family, environment, "DuringMajorUpgrade"); err != nil {
		t.Fatal(err)
	}
	if call, body := lastCall(t, srv); call != "PUT "+pathPrefix+"appSourceAppsUpdateCadence" || !reflect.DeepEqual(body, map[string]any{"value": "DuringMajorUpgrade"}) {
		t.Errorf("request = %s %v", call, body)
	}

	if err := svc.SetPartnerAccess(ctx, family, environment, &PartnerAccessRequest{
		Status: "AllowSelectedPartnerTenants", AllowedPartnerTenantIDs: []string{"00000000-0000-0000-0000-000000000002"},
	}); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"status": "AllowSelectedPartnerTenants", "allowedPartnerTenantIds": []any{"00000000-0000-0000-0000-000000000002"}}
	if call, body := lastCall(t, srv); call != "PUT "+pathPrefix+"partneraccess" || !reflect.DeepEqual(body, want) {
		t.Errorf("request = %s %v, want %v", call, body, want)
	}

	got, err := svc.GetPartnerAccess(ctx, family, environment)
	if err != nil || got.Status != "AllowSelectedPartnerTenants" || len(got.AllowedPartnerTenantIDs) != 1 {
		t.Errorf("GetPartnerAccess() = %+v, %v", got, err)
	}

	// API errors of the setters are passed through.
	failing, fsrv := newTestService(t)
	for _, m := range []string{http.MethodPut, http.MethodPost, http.MethodGet} {
		handleError(fsrv, m, "{name}", http.StatusBadRequest, "EnvironmentNotActive")
	}
	for name, call := range map[string]func() error{
		"cadence": func() error { return failing.SetAppUpdateCadence(ctx, family, environment, "Default") },
		"partner access": func() error {
			return failing.SetPartnerAccess(ctx, family, environment, &PartnerAccessRequest{Status: "Disabled"})
		},
		"security group": func() error {
			return failing.SetSecurityGroup(ctx, family, environment, "00000000-0000-0000-0000-000000000e01")
		},
		"m365": func() error { return failing.SetAccessWithM365Licenses(ctx, family, environment, true) },
		"get partner": func() error {
			_, err := failing.GetPartnerAccess(ctx, family, environment)
			return err
		},
	} {
		if err := call(); client.ErrorCode(err) != "EnvironmentNotActive" {
			t.Errorf("%s: error = %v, want the API error", name, err)
		}
	}
}

func TestService_GetTimeZones(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodGet, "applications/settings/timezones", http.StatusOK, map[string]any{"value": []map[string]any{
		{"id": "UTC", "displayName": "(UTC) Coordinated Universal Time", "currentUtcOffset": "+00:00", "supportsDaylightSavingTime": false},
	}})
	got, err := svc.GetTimeZones(context.Background())
	if err != nil || len(got) != 1 || got[0].ID != "UTC" || got[0].CurrentUTCOffset != "+00:00" {
		t.Errorf("GetTimeZones() = %+v, %v", got, err)
	}
}

// TestService_SetAppInsightsKeyNotRetried checks that setting or clearing the key,
// which restarts the environment, is sent once when the service fails.
func TestService_SetAppInsightsKeyNotRetried(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"InstrumentationKey=00000000-0000-0000-0000-000000000e02", ""} {
		svc, srv := newTestService(t)
		handleError(srv, http.MethodPost, "appinsightskey", http.StatusInternalServerError, "Unknown")
		if err := svc.SetAppInsightsKey(context.Background(), family, environment, key); client.ErrorCode(err) != "Unknown" {
			t.Errorf("key %q: error = %v", key, err)
		}
		if n := len(srv.Requests()); n != 1 {
			t.Errorf("key %q: sent %d requests, want 1", key, n)
		}
	}
}
