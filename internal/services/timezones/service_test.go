// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package timezones

import (
	"context"
	"net/http"
	"testing"

	"github.com/axiansinfoma/go-bcadmin"
	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

func TestService_GetTimeZones(t *testing.T) {
	t.Parallel()
	srv := bcadmintest.NewServer(t)
	srv.HandleJSON(http.MethodGet, "applications/settings/timezones", http.StatusOK, map[string]any{"value": []map[string]any{
		{"id": "Romance Standard Time", "displayName": "(UTC+01:00) Brussels, Copenhagen, Madrid, Paris", "currentUtcOffset": "+01:00", "supportsDaylightSavingTime": true},
		{"id": "UTC", "displayName": "(UTC) Coordinated Universal Time", "currentUtcOffset": "+00:00", "supportsDaylightSavingTime": false},
	}})
	got, err := NewService(client.New(srv.NewClient(t), "")).GetTimeZones(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "Romance Standard Time" || got[0].CurrentUTCOffset != "+01:00" || !got[0].SupportsDaylightSavingTime || got[1].SupportsDaylightSavingTime {
		t.Errorf("GetTimeZones() = %+v", got)
	}

	failing := bcadmintest.NewServer(t)
	failing.Handle(http.MethodGet, "applications/settings/timezones", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusUnauthorized, "Unauthorized", "no access")
	})
	if _, err := NewService(client.New(failing.NewClient(t), "")).GetTimeZones(context.Background()); bcadmin.ErrorCode(err) != "Unauthorized" {
		t.Errorf("error = %v, want the API error", err)
	}
}
