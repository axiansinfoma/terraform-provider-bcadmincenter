// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package available_applications

import (
	"context"
	"net/http"
	"testing"

	"github.com/axiansinfoma/go-bcadmin/bcadmintest"

	"github.com/axiansinfoma/terraform-provider-bcadmincenter/internal/client"
)

func TestService_GetAvailableApplications(t *testing.T) {
	tests := []struct {
		name           string
		responseBody   interface{}
		responseStatus int
		wantErr        bool
		wantFamilies   int
		wantCountries  int // Expected countries for first family
	}{
		{
			name: "successful response with BusinessCentral",
			responseBody: AvailableApplicationsResponse{
				Value: []ApplicationFamily{
					{
						ApplicationFamily: "BusinessCentral",
						CountriesRingDetails: []CountryRingDetails{
							{
								CountryCode: "US",
								Rings: []Ring{
									{
										Name:           "PROD",
										ProductionRing: true,
										FriendlyName:   "Production",
									},
									{
										Name:           "PREVIEW",
										ProductionRing: false,
										FriendlyName:   "Preview",
									},
								},
							},
							{
								CountryCode: "GB",
								Rings: []Ring{
									{
										Name:           "PROD",
										ProductionRing: true,
										FriendlyName:   "Production",
									},
								},
							},
						},
					},
				},
			},
			responseStatus: http.StatusOK,
			wantErr:        false,
			wantFamilies:   1,
			wantCountries:  2,
		},
		{
			name: "successful response with multiple families",
			responseBody: AvailableApplicationsResponse{
				Value: []ApplicationFamily{
					{
						ApplicationFamily: "BusinessCentral",
						CountriesRingDetails: []CountryRingDetails{
							{
								CountryCode: "US",
								Rings: []Ring{
									{
										Name:           "PROD",
										ProductionRing: true,
										FriendlyName:   "Production",
									},
								},
							},
						},
					},
					{
						ApplicationFamily: "FinancialManagement",
						CountriesRingDetails: []CountryRingDetails{
							{
								CountryCode: "DK",
								Rings: []Ring{
									{
										Name:           "PROD",
										ProductionRing: true,
										FriendlyName:   "Production",
									},
								},
							},
						},
					},
				},
			},
			responseStatus: http.StatusOK,
			wantErr:        false,
			wantFamilies:   2,
			wantCountries:  1,
		},
		{
			name:           "empty response",
			responseBody:   AvailableApplicationsResponse{Value: []ApplicationFamily{}},
			responseStatus: http.StatusOK,
			wantErr:        false,
			wantFamilies:   0,
		},
		{
			name:           "server error",
			responseBody:   map[string]string{"error": "internal server error"},
			responseStatus: http.StatusInternalServerError,
			wantErr:        true,
		},
		{
			name:           "unauthorized",
			responseBody:   map[string]string{"error": "unauthorized"},
			responseStatus: http.StatusUnauthorized,
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, srv := newTestService(t, tt.responseStatus, tt.responseBody)

			// Call the method.
			result, err := svc.GetAvailableApplications(context.Background())

			// Check error expectation.
			if (err != nil) != tt.wantErr {
				t.Errorf("GetAvailableApplications() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if r, ok := srv.LastRequest(); !ok || r.Method != http.MethodGet || r.Path != "/admin/v2.29/applications/" {
				t.Errorf("request = %+v, want GET /admin/v2.29/applications/", r)
			}

			if tt.wantErr {
				return
			}

			// Verify results.
			if len(result.Value) != tt.wantFamilies {
				t.Errorf("GetAvailableApplications() returned %d families, want %d", len(result.Value), tt.wantFamilies)
			}

			if tt.wantFamilies > 0 && tt.wantCountries > 0 {
				if len(result.Value[0].CountriesRingDetails) != tt.wantCountries {
					t.Errorf("First family has %d countries, want %d", len(result.Value[0].CountriesRingDetails), tt.wantCountries)
				}
			}
		})
	}
}

func TestService_GetApplicationFamily(t *testing.T) {
	tests := []struct {
		name           string
		familyName     string
		responseBody   interface{}
		responseStatus int
		wantErr        bool
		wantCountries  int
		errContains    string
	}{
		{
			name:       "successful retrieval of BusinessCentral",
			familyName: "BusinessCentral",
			responseBody: AvailableApplicationsResponse{
				Value: []ApplicationFamily{
					{
						ApplicationFamily: "BusinessCentral",
						CountriesRingDetails: []CountryRingDetails{
							{
								CountryCode: "US",
								Rings: []Ring{
									{
										Name:           "PROD",
										ProductionRing: true,
										FriendlyName:   "Production",
									},
								},
							},
							{
								CountryCode: "GB",
								Rings: []Ring{
									{
										Name:           "PROD",
										ProductionRing: true,
										FriendlyName:   "Production",
									},
								},
							},
						},
					},
				},
			},
			responseStatus: http.StatusOK,
			wantErr:        false,
			wantCountries:  2,
		},
		{
			name:       "application family not found",
			familyName: "NonExistent",
			responseBody: AvailableApplicationsResponse{
				Value: []ApplicationFamily{
					{
						ApplicationFamily: "BusinessCentral",
						CountriesRingDetails: []CountryRingDetails{
							{
								CountryCode: "US",
								Rings:       []Ring{{Name: "PROD", ProductionRing: true, FriendlyName: "Production"}},
							},
						},
					},
				},
			},
			responseStatus: http.StatusOK,
			wantErr:        true,
			errContains:    "not found",
		},
		{
			name:           "server error",
			familyName:     "BusinessCentral",
			responseBody:   map[string]string{"error": "internal server error"},
			responseStatus: http.StatusInternalServerError,
			wantErr:        true,
		},
		{
			name:       "case sensitive family name",
			familyName: "businesscentral", // lowercase
			responseBody: AvailableApplicationsResponse{
				Value: []ApplicationFamily{
					{
						ApplicationFamily: "BusinessCentral", // PascalCase
						CountriesRingDetails: []CountryRingDetails{
							{
								CountryCode: "US",
								Rings:       []Ring{{Name: "PROD", ProductionRing: true, FriendlyName: "Production"}},
							},
						},
					},
				},
			},
			responseStatus: http.StatusOK,
			wantErr:        true,
			errContains:    "not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, srv := newTestService(t, tt.responseStatus, tt.responseBody)

			// Call the method.
			result, err := svc.GetApplicationFamily(context.Background(), tt.familyName)

			// Check error expectation.
			if (err != nil) != tt.wantErr {
				t.Errorf("GetApplicationFamily() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			_ = srv
			if tt.wantErr {
				if tt.errContains != "" && err != nil {
					if !contains(err.Error(), tt.errContains) {
						t.Errorf("GetApplicationFamily() error = %v, want error containing %v", err, tt.errContains)
					}
				}
				return
			}

			// Verify results.
			if result.ApplicationFamily != tt.familyName {
				t.Errorf("GetApplicationFamily() returned family %s, want %s", result.ApplicationFamily, tt.familyName)
			}

			if len(result.CountriesRingDetails) != tt.wantCountries {
				t.Errorf("GetApplicationFamily() returned %d countries, want %d", len(result.CountriesRingDetails), tt.wantCountries)
			}
		})
	}
}

func TestNewService(t *testing.T) {
	c := client.New(nil, "")
	if svc := NewService(c); svc == nil || svc.client != c {
		t.Error("NewService() did not set client correctly")
	}
}

// newTestService returns a service whose requests for the available
// applications are answered with status and body.
func newTestService(t *testing.T, status int, body any) (*Service, *bcadmintest.Server) {
	t.Helper()
	srv := bcadmintest.NewServer(t)
	srv.Handle(http.MethodGet, "applications/{$}", func(w http.ResponseWriter, _ *http.Request) {
		bcadmintest.WriteJSON(w, status, body)
	})
	return NewService(client.New(srv.NewClient(t), "")), srv
}

// contains checks if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && stringContains(s, substr)))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
