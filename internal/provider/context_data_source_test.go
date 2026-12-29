// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccContext_holdsOnlySetKeys(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: factories(),
		Steps: []resource.TestStep{{
			Config: `
provider "resourcenamingtool" {
  components = {
    basename = { fullname = "payroll" }
  }
}

data "resourcenamingtool_context" "this" {}

output "value" {
  value = data.resourcenamingtool_context.this.value
}
`,
			ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectKnownOutputValue("value", knownvalue.ObjectExact(map[string]knownvalue.Check{
				"basename": knownvalue.ObjectExact(map[string]knownvalue.Check{"fullname": knownvalue.StringExact("payroll")}),
			}))},
		}},
	})
}

func TestAccContext_noProviderBlock(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: factories(),
		Steps: []resource.TestStep{{
			Config: `
data "resourcenamingtool_context" "this" {}

output "keys" {
  value = length(keys(data.resourcenamingtool_context.this.value))
}
`,
			ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectKnownOutputValue("keys", knownvalue.Int64Exact(0))},
		}},
	})
}

func TestAccContext_errors(t *testing.T) {
	tests := map[string]struct{ config, want string }{
		"unknown setting": {`
resource "terraform_data" "late" {
  input = "payroll"
}

provider "resourcenamingtool" {
  components = {
    basename = { fullname = terraform_data.late.output }
  }
}
`, `(?s)components.*not\s+known`},
		"component named patterns": {`
provider "resourcenamingtool" {
  components = {
    patterns = { fullname = "a" }
  }
}
`, `(?s)patterns.*reserved`},
		"component named resource_type": {`
provider "resourcenamingtool" {
  components = {
    resource_type = { fullname = "a" }
  }
}
`, `(?s)resource_type.*reserved`},
		"component named components": {`
provider "resourcenamingtool" {
  components = {
    components = { fullname = "a" }
  }
}
`, `(?s)components.*reserved`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
				ProtoV6ProviderFactories: factories(),
				Steps: []resource.TestStep{{
					Config:      tc.config + "\ndata \"resourcenamingtool_context\" \"this\" {}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
