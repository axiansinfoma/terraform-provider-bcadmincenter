// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/axiansinfoma/go-bcadmin"
	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/constants"
)

// recordingCredential returns bcadmintest.Token and records each token request.
type recordingCredential struct {
	mu       sync.Mutex
	requests []policy.TokenRequestOptions
}

func (c *recordingCredential) GetToken(_ context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.requests = append(c.requests, opts)
	return azcore.AccessToken{Token: bcadmintest.Token, ExpiresOn: time.Now().Add(time.Hour)}, nil
}

func (c *recordingCredential) last() policy.TokenRequestOptions {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.requests[len(c.requests)-1]
}

// newTestAdmin returns a Client whose go-bcadmin client is built with the
// provider's options and sends its requests to srv.
func newTestAdmin(t *testing.T, srv *bcadmintest.Server, cred azcore.TokenCredential) *Client {
	t.Helper()
	opts := adminOptions(srv.URL(), constants.DefaultAPIVersion, "1.2.3")
	opts.Transport = srv.ClientOptions().Transport
	admin, err := bcadmin.NewClient(cred, opts)
	if err != nil {
		t.Fatal(err)
	}
	return &Client{credential: cred, tenantID: "00000000-0000-0000-0000-000000000001", admin: admin}
}

func TestAdminOptions(t *testing.T) {
	t.Parallel()
	srv := bcadmintest.NewServer(t)
	srv.HandleJSON(http.MethodGet, "environments/quotas", http.StatusOK, map[string]any{})
	cred := &recordingCredential{}
	c := newTestAdmin(t, srv, cred)
	if _, err := c.Admin().Tenant().Quotas(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, want := cred.last().Scopes, []string{constants.BusinessCentralResourceID + "/.default"}; len(got) != 1 || got[0] != want[0] {
		t.Errorf("token scopes = %v, want %v", got, want)
	}
	r, _ := srv.LastRequest()
	if r.Path != "/admin/"+constants.DefaultAPIVersion+"/environments/quotas" {
		t.Errorf("path = %s", r.Path)
	}
	if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "tf-bcadmincenter/1.2.3 ") {
		t.Errorf("User-Agent = %q, want the provider name and version first", ua)
	}
	if got := adminOptions("https://example.com", "v2.29", "").Retry.TryTimeout; got != requestTimeout {
		t.Errorf("TryTimeout = %v, want %v", got, requestTimeout)
	}
}

func TestApplicationID(t *testing.T) {
	t.Parallel()
	for version, want := range map[string]string{
		"":                       "tf-bcadmincenter",
		"0.3.0":                  "tf-bcadmincenter/0.3.0",
		"dev":                    "tf-bcadmincenter/dev",
		"0.3.0-rc.1+build.12345": "tf-bcadmincenter",
	} {
		if got := applicationID(version); got != want || len(got) > maxApplicationID {
			t.Errorf("applicationID(%q) = %q, want %q", version, got, want)
		}
	}
}

func TestAdminRefusesHTTPInReleaseBuilds(t *testing.T) {
	t.Parallel()
	for _, u := range []string{"http://localhost:8080", "HTTP://localhost:8080"} {
		_, err := newAdminClient(&recordingCredential{}, u, "v2.29", "")
		if testingBuild && err != nil {
			t.Errorf("testing build: %s refused: %v", u, err)
		}
		if !testingBuild && err == nil {
			t.Errorf("release build: %s accepted", u)
		}
	}
}

// TestForTenantAdmin checks that the go-bcadmin client of ForTenant requests
// tokens for the given tenant and the provider client for its own.
func TestForTenantAdmin(t *testing.T) {
	t.Parallel()
	srv := bcadmintest.NewServer(t)
	srv.HandleJSON(http.MethodGet, "environments/quotas", http.StatusOK, map[string]any{})
	cred := &recordingCredential{}
	c := newTestAdmin(t, srv, cred)
	ctx := context.Background()

	other := c.ForTenant("00000000-0000-0000-0000-000000000002")
	if other.GetTenantID() != "00000000-0000-0000-0000-000000000002" || other.Admin() == nil || other.Admin() == c.Admin() {
		t.Fatalf("ForTenant() = %+v", other)
	}
	if _, err := other.Admin().Tenant().Quotas(ctx); err != nil {
		t.Fatal(err)
	}
	if got := cred.last().TenantID; got != "00000000-0000-0000-0000-000000000002" {
		t.Errorf("ForTenant token tenant = %q", got)
	}
	if _, err := c.Admin().Tenant().Quotas(ctx); err != nil {
		t.Fatal(err)
	}
	if got := cred.last().TenantID; got != "" {
		t.Errorf("provider token tenant = %q, want the credential's default", got)
	}
	for _, id := range []string{"", c.GetTenantID()} {
		if c.ForTenant(id) != c {
			t.Errorf("ForTenant(%q) did not return the client itself", id)
		}
	}
}

func TestIsNotFoundAndErrorCode(t *testing.T) {
	t.Parallel()
	srv := bcadmintest.NewServer(t)
	srv.Handle(http.MethodGet, "environments/quotas", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusNotFound, "EnvironmentNotFound", "not found")
	})
	srv.Handle(http.MethodGet, "environments/usedstorage", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteError(w, http.StatusBadRequest, "EnvironmentNotFound", "not found")
	})
	c := newTestAdmin(t, srv, &recordingCredential{})
	_, notFound := c.Admin().Tenant().Quotas(context.Background())
	_, badRequest := c.Admin().Tenant().UsedStorage(context.Background())
	for name, tc := range map[string]struct {
		err      error
		notFound bool
		code     string
	}{
		"go-bcadmin 404": {fmt.Errorf("wrapped: %w", notFound), true, "EnvironmentNotFound"},
		"go-bcadmin 400": {badRequest, false, "EnvironmentNotFound"},
		"helper 404":     {&AdminCenterError{StatusCode: http.StatusNotFound, Code: "NotFound"}, true, "NotFound"},
		"plain error":    {errors.New("404"), false, ""},
		"nil":            {nil, false, ""},
	} {
		if got := IsNotFound(tc.err); got != tc.notFound {
			t.Errorf("%s: IsNotFound = %v, want %v", name, got, tc.notFound)
		}
		if got := ErrorCode(tc.err); got != tc.code {
			t.Errorf("%s: ErrorCode = %q, want %q", name, got, tc.code)
		}
	}
}
