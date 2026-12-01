// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package authorized_entra_apps

import (
	"context"
	"net/http"
	"testing"

	"github.com/axiansinfoma/go-bcadmin"
	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

const testAppID = "00000000-0000-0000-0000-000000000b01"

// newTestService returns a service backed by a fake Admin Center server.
func newTestService(t *testing.T) (*Service, *bcadmintest.Server) {
	t.Helper()
	srv := bcadmintest.NewServer(t)
	return NewService(client.New(srv.NewClient(t), "")), srv
}

// lastRequest returns the method and path of the server's last request.
func lastRequest(t *testing.T, srv *bcadmintest.Server) string {
	t.Helper()
	r, ok := srv.LastRequest()
	if !ok {
		t.Fatal("no request")
	}
	return r.Method + " " + r.Path
}

func TestService_ListAuthorizedApps(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	// The API returns a bare array.
	srv.HandleJSON(http.MethodGet, "authorizedAadApps", http.StatusOK, []map[string]any{
		{"appId": testAppID, "isAdminConsentGranted": false},
		{"appId": "00000000-0000-0000-0000-000000000b02", "isAdminConsentGranted": true},
	})
	apps, err := svc.ListAuthorizedApps(context.Background())
	if err != nil || len(apps) != 2 || apps[0].AppID != testAppID || apps[0].IsAdminConsentGranted || !apps[1].IsAdminConsentGranted {
		t.Errorf("ListAuthorizedApps() = %+v, %v", apps, err)
	}
	if got := lastRequest(t, srv); got != "GET /admin/v2.29/authorizedAadApps" {
		t.Errorf("request = %s", got)
	}

	failing, fsrv := newTestService(t)
	fsrv.Handle(http.MethodGet, "authorizedAadApps", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusForbidden, "Forbidden", "app-only authentication is not supported")
	})
	if _, err := failing.ListAuthorizedApps(context.Background()); bcadmin.ErrorCode(err) != "Forbidden" {
		t.Errorf("error = %v, want the API error", err)
	}
}

func TestService_AuthorizeApp(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodPut, "authorizedAadApps/{id}", http.StatusOK, map[string]any{"appId": testAppID, "isAdminConsentGranted": false})
	app, err := svc.AuthorizeApp(context.Background(), testAppID)
	if err != nil || app.AppID != testAppID {
		t.Errorf("AuthorizeApp() = %+v, %v", app, err)
	}
	if got := lastRequest(t, srv); got != "PUT /admin/v2.29/authorizedAadApps/"+testAppID {
		t.Errorf("request = %s", got)
	}
	if _, err := svc.AuthorizeApp(context.Background(), ""); err == nil {
		t.Error("empty app ID: no error")
	}
}

func TestService_RemoveAuthorizedApp(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.Handle(http.MethodDelete, "authorizedAadApps/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	if err := svc.RemoveAuthorizedApp(context.Background(), testAppID); err != nil {
		t.Fatal(err)
	}
	if got := lastRequest(t, srv); got != "DELETE /admin/v2.29/authorizedAadApps/"+testAppID {
		t.Errorf("request = %s", got)
	}

	missing, msrv := newTestService(t)
	msrv.Handle(http.MethodDelete, "authorizedAadApps/{id}", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusNotFound, "NotFound", "app not authorized")
	})
	if err := missing.RemoveAuthorizedApp(context.Background(), testAppID); !client.IsNotFound(err) {
		t.Errorf("error = %v, want a not found error", err)
	}
}

func TestService_GetManageableTenants(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodGet, "authorizedAadApps/manageableTenants", http.StatusOK, map[string]any{"value": []map[string]any{
		{"entraTenantId": "00000000-0000-0000-0000-000000000001"},
		{"entraTenantId": "00000000-0000-0000-0000-000000000002"},
	}})
	tenants, err := svc.GetManageableTenants(context.Background())
	if err != nil || len(tenants) != 2 || tenants[1].EntraTenantID != "00000000-0000-0000-0000-000000000002" {
		t.Errorf("GetManageableTenants() = %+v, %v", tenants, err)
	}
}
