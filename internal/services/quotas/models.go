// Copyright (c) 2025 Axians Infoma GmbH
// SPDX-License-Identifier: MPL-2.0

package quotas

// Quotas are the environment and storage limits of the tenant and how much of
// them is in use.
type Quotas struct {
	// ProductionEnvironmentsQuota and SandboxEnvironmentsQuota are the
	// maximum numbers of environments.
	ProductionEnvironmentsQuota int64
	SandboxEnvironmentsQuota    int64
	// ProductionEnvironmentsAllocated and SandboxEnvironmentsAllocated are the
	// numbers of environments of each type in the tenant's environment list.
	ProductionEnvironmentsAllocated int64
	SandboxEnvironmentsAllocated    int64
	// The storage limits in kilobytes: by default, from user licenses, from
	// additional capacity, and in total.
	StorageDefaultKB            int64
	StorageUserLicensesKB       int64
	StorageAdditionalCapacityKB int64
	StorageQuotaKB              int64
	// StorageAllocatedKB is the database storage used by all environments.
	StorageAllocatedKB int64
}

// kilobytesPerGB converts the API's kilobytes to the gigabytes of the
// *_gb attributes (1 GB = 1024 x 1024 KB).
const kilobytesPerGB = 1024 * 1024
