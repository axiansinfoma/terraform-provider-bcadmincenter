// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package authorized_entra_apps

import "github.com/axiansinfoma/go-bcadmin"

// AuthorizedApp is a Microsoft Entra app authorized to call the Admin Center API.
type AuthorizedApp = bcadmin.AuthorizedApp

// ManageableTenant is a tenant in which the calling app is authorized.
type ManageableTenant = bcadmin.ManageableTenant
