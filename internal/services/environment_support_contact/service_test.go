// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package environmentsupportcontact

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/axiansinfoma/go-bcadmin"
	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

const contactPath = "support/applications/{family}/environments/{env}/supportcontact"

// newTestService returns a service backed by a fake Admin Center server.
func newTestService(t *testing.T) (*Service, *bcadmintest.Server) {
	t.Helper()
	srv := bcadmintest.NewServer(t)
	return NewService(client.New(srv.NewClient(t), "")), srv
}

func TestService_Get(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodGet, contactPath, http.StatusOK,
		map[string]any{"name": "Contoso Support", "email": "support@contoso.com", "url": "https://support.contoso.com"})
	got, err := svc.Get(context.Background(), "BusinessCentral", "my sandbox")
	if err != nil || got == nil || got.Name != "Contoso Support" || got.URL != "https://support.contoso.com" {
		t.Fatalf("Get() = %+v, %v", got, err)
	}
	if r, _ := srv.LastRequest(); r.Path != "/admin/v2.29/support/applications/BusinessCentral/environments/my%20sandbox/supportcontact" {
		t.Errorf("path = %s", r.Path)
	}
}

// TestService_GetNotConfigured checks which errors mean that no support
// contact is configured.
func TestService_GetNotConfigured(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		status   int
		code     string
		wantNil  bool
		wantCode string
	}{
		// The API answers a missing support contact with a bare 404.
		"bare 404":              {http.StatusNotFound, "", true, ""},
		"resource not found":    {http.StatusBadRequest, "ResourceNotFound", true, ""},
		"environment not found": {http.StatusBadRequest, "EnvironmentNotFound", true, ""},
		"other error":           {http.StatusBadRequest, "ValidationError", false, "ValidationError"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			svc, srv := newTestService(t)
			srv.Handle(http.MethodGet, contactPath, func(w http.ResponseWriter, _ *http.Request) {
				if tc.code == "" {
					w.WriteHeader(tc.status)
					return
				}
				bcadmintest.WriteError(w, tc.status, tc.code, "failed")
			})
			got, err := svc.Get(context.Background(), "BusinessCentral", "sb")
			if tc.wantNil {
				if got != nil || err != nil {
					t.Errorf("Get() = %+v, %v; want nil, nil", got, err)
				}
				return
			}
			if bcadmin.ErrorCode(err) != tc.wantCode {
				t.Errorf("Get() error = %v, want code %s", err, tc.wantCode)
			}
		})
	}
}

func TestService_Set(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodPut, contactPath, http.StatusOK, map[string]any{"name": "N", "email": "n@contoso.com", "url": ""})
	got, err := svc.Set(context.Background(), "BusinessCentral", "sb", &SupportContact{Name: "N", Email: "n@contoso.com"})
	if err != nil || got.Email != "n@contoso.com" {
		t.Fatalf("Set() = %+v, %v", got, err)
	}
	r, _ := srv.LastRequest()
	var body map[string]any
	if err := json.Unmarshal(r.Body, &body); err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"name": "N", "email": "n@contoso.com", "url": ""}; r.Method != http.MethodPut || !reflect.DeepEqual(body, want) {
		t.Errorf("request = %s %v, want PUT %v", r.Method, body, want)
	}
}

func TestIsNotFoundError(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"nil":                {nil, false},
		"wrapped helper 404": {fmt.Errorf("w: %w", &client.AdminCenterError{StatusCode: http.StatusNotFound}), true},
		"helper code":        {&client.AdminCenterError{Code: "ResourceNotFound"}, true},
		// "404" in a message must not mean not-found.
		"untyped": {errors.New("dial tcp 10.0.0.404:443: connection refused"), false},
	} {
		if got := isNotFoundError(tc.err); got != tc.want {
			t.Errorf("%s: isNotFoundError() = %v, want %v", name, got, tc.want)
		}
	}
}
