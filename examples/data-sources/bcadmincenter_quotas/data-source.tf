# Copyright (c) 2025 Axians Infoma GmbH
# SPDX-License-Identifier: MPL-2.0

# Query tenant environment quotas

terraform {
  required_providers {
    bcadmincenter = {
      source = "axiansinfoma/bcadmincenter"
    }
  }
}

data "bcadmincenter_quotas" "tenant" {}

# Output quota information
output "environment_capacity" {
  value = {
    production = {
      quota     = data.bcadmincenter_quotas.tenant.production_environments_quota
      allocated = data.bcadmincenter_quotas.tenant.production_environments_allocated
      available = data.bcadmincenter_quotas.tenant.production_environments_available
    }
    sandbox = {
      quota     = data.bcadmincenter_quotas.tenant.sandbox_environments_quota
      allocated = data.bcadmincenter_quotas.tenant.sandbox_environments_allocated
      available = data.bcadmincenter_quotas.tenant.sandbox_environments_available
    }
    storage = {
      quota_gb     = data.bcadmincenter_quotas.tenant.storage_quota_gb
      allocated_gb = data.bcadmincenter_quotas.tenant.storage_allocated_gb
      available_gb = data.bcadmincenter_quotas.tenant.storage_available_gb
    }
  }
}

# Warn when the tenant runs out of capacity. Do not use the *_available
# attributes in count or for_each of the environments you create: creating an
# environment lowers the value, and the next plan would remove it again.
check "environment_capacity" {
  assert {
    condition     = data.bcadmincenter_quotas.tenant.production_environments_available >= 0
    error_message = "The tenant has more production environments than its quota allows."
  }
  assert {
    condition     = data.bcadmincenter_quotas.tenant.sandbox_environments_available > 0
    error_message = "No sandbox environment can be created: the sandbox quota is used up."
  }
}
