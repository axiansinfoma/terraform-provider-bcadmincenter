// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package notificationrecipients

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/axiansinfoma/go-bcadmin"
	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

const (
	recipientA = "00000000-0000-0000-0000-000000000c01"
	recipientB = "00000000-0000-0000-0000-000000000c02"
)

// newTestService returns a service backed by a fake Admin Center server that
// lists two recipients.
func newTestService(t *testing.T) (*Service, *bcadmintest.Server) {
	t.Helper()
	srv := bcadmintest.NewServer(t)
	srv.HandleJSON(http.MethodGet, "settings/notification/recipients", http.StatusOK, map[string]any{"value": []map[string]any{
		{"id": recipientA, "email": "admin@contoso.com", "name": "Contoso Admin"},
		{"id": recipientB, "email": "ops@contoso.com", "name": "Contoso Ops"},
	}})
	return NewService(client.New(srv.NewClient(t), "")), srv
}

func TestService_List(t *testing.T) {
	t.Parallel()
	svc, _ := newTestService(t)
	got, err := svc.List(context.Background())
	if err != nil || len(got) != 2 || got[1].Email != "ops@contoso.com" {
		t.Errorf("List() = %+v, %v", got, err)
	}
}

func TestService_Get(t *testing.T) {
	t.Parallel()
	svc, _ := newTestService(t)
	got, err := svc.Get(context.Background(), "00000000-0000-0000-0000-000000000C02")
	if err != nil || got == nil || got.ID != recipientB {
		t.Errorf("Get() = %+v, %v; want recipient B (IDs compare case-insensitively)", got, err)
	}
	got, err = svc.Get(context.Background(), "00000000-0000-0000-0000-000000000c99")
	if err != nil || got != nil {
		t.Errorf("Get(missing) = %+v, %v; want nil, nil", got, err)
	}

	failing := bcadmintest.NewServer(t)
	failing.Handle(http.MethodGet, "settings/notification/recipients", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusBadRequest, "BadRequest", "failed")
	})
	if got, err := NewService(client.New(failing.NewClient(t), "")).Get(context.Background(), recipientA); err == nil || got != nil {
		t.Errorf("Get() on a failing API = %+v, %v; want an error", got, err)
	}
}

func TestService_Create(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodPut, "settings/notification/recipients", http.StatusOK,
		map[string]any{"id": recipientA, "email": "admin@contoso.com", "name": "Contoso Admin"})
	got, err := svc.Create(context.Background(), "admin@contoso.com", "Contoso Admin")
	if err != nil || got.ID != recipientA {
		t.Fatalf("Create() = %+v, %v", got, err)
	}
	r, _ := srv.LastRequest()
	var body map[string]any
	if err := json.Unmarshal(r.Body, &body); err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"email": "admin@contoso.com", "name": "Contoso Admin"}; r.Method != http.MethodPut || !reflect.DeepEqual(body, want) {
		t.Errorf("request = %s %v, want PUT %v", r.Method, body, want)
	}
}

func TestService_CreateNotRetried(t *testing.T) {
	t.Parallel()
	srv := bcadmintest.NewServer(t)
	srv.Handle(http.MethodPut, "settings/notification/recipients", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusInternalServerError, "Unknown", "failed")
	})
	if _, err := NewService(client.New(srv.NewClient(t), "")).Create(context.Background(), "admin@contoso.com", "Admin"); bcadmin.ErrorCode(err) != "Unknown" {
		t.Errorf("error = %v", err)
	}
	if n := len(srv.Requests()); n != 1 {
		t.Errorf("sent %d requests, want 1: a retried create can add a duplicate recipient", n)
	}
}

func TestService_Delete(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.Handle(http.MethodDelete, "settings/notification/recipients/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	if err := svc.Delete(context.Background(), recipientA); err != nil {
		t.Fatal(err)
	}
	if r, _ := srv.LastRequest(); r.Method != http.MethodDelete || r.Path != "/admin/v2.29/settings/notification/recipients/"+recipientA {
		t.Errorf("request = %s %s", r.Method, r.Path)
	}
}

func TestService_GetNotificationSettings(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.HandleJSON(http.MethodGet, "settings/notification", http.StatusOK, map[string]any{
		"aadTenantId": "00000000-0000-0000-0000-000000000001",
		"recipients":  []map[string]any{{"id": recipientA, "email": "admin@contoso.com", "name": "Contoso Admin"}},
	})
	got, err := svc.GetNotificationSettings(context.Background())
	if err != nil || got.AADTenantID != "00000000-0000-0000-0000-000000000001" || len(got.Recipients) != 1 {
		t.Errorf("GetNotificationSettings() = %+v, %v", got, err)
	}
}

// TestService_InvalidInput checks that invalid input is refused before any
// request is sent.
func TestService_InvalidInput(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	ctx := context.Background()
	if _, err := svc.Create(ctx, "admin@contoso.com", ""); err == nil {
		t.Error("Create() with an empty name: no error")
	}
	if _, err := svc.Create(ctx, "", "Admin"); err == nil {
		t.Error("Create() with an empty email: no error")
	}
	if err := svc.Delete(ctx, ""); err == nil {
		t.Error("Delete() with an empty ID: no error")
	}
	if n := len(srv.Requests()); n != 0 {
		t.Errorf("invalid input sent %d requests", n)
	}
}

// TestService_DeleteNotFound checks that deleting a missing recipient gives
// an error the resource treats as already deleted.
func TestService_DeleteNotFound(t *testing.T) {
	t.Parallel()
	svc, srv := newTestService(t)
	srv.Handle(http.MethodDelete, "settings/notification/recipients/{id}", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusNotFound, "NotFound", "recipient not found")
	})
	if err := svc.Delete(context.Background(), recipientA); !client.IsNotFound(err) {
		t.Errorf("Delete() error = %v, want a not found error", err)
	}
}
