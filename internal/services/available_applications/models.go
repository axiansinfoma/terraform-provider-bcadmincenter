// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package available_applications

import "github.com/axiansinfoma/go-bcadmin"

// Ring is a release ring of an application family in a country.
type Ring = bcadmin.Ring

// CountryRingDetails holds the rings available in a country.
type CountryRingDetails = bcadmin.CountryRingDetails

// ApplicationFamily is an application family with its countries and rings.
type ApplicationFamily = bcadmin.ApplicationFamily

// AvailableApplicationsResponse holds the available application families.
type AvailableApplicationsResponse struct {
	Value []ApplicationFamily
}
