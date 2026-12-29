// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// factories returns a provider server of its own for one test, so that tests
// cannot see each other's configuration.
func factories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"resourcenamingtool": providerserver.NewProtocol6WithError(New("test")()),
	}
}

const defaults = `
provider "resourcenamingtool" {
  resource_type = "azurerm_resource_group"
  components = {
    basename    = { fullname = "payroll" }
    environment = { fullname = "production", shortcode = "prd", char = "p" }
    region      = { fullname = "westeurope", shortcode = "we" }
    instance    = { fullname = "01" }
  }
  patterns = {
    with_instance = "{basename}[-{instance}]"
  }
}

data "resourcenamingtool_context" "this" {}
`

func outputName(expression string) string {
	return `
output "name" {
  value = provider::resourcenamingtool::generate_resource_name(` + expression + `)
}
`
}

// runName applies config and expects the name output. The test framework also
// fails when a second plan is not empty.
func runName(t *testing.T, config, want string) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: factories(),
		Steps: []resource.TestStep{{
			Config:            config,
			ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectKnownOutputValue("name", knownvalue.StringExact(want))},
		}},
	})
}

func TestAccName_literalDefaults(t *testing.T) {
	runName(t, defaults+outputName("data.resourcenamingtool_context.this.value"), "rg-payroll-prd-we")
}

func TestAccName_variableDefault(t *testing.T) {
	runName(t, `
variable "environment" {
  default = "production"
}

provider "resourcenamingtool" {
  components = {
    basename    = { fullname = "payroll" }
    environment = { fullname = var.environment, shortcode = "prd" }
    region      = { fullname = "westeurope", shortcode = "we" }
  }
}

data "resourcenamingtool_context" "this" {}
`+outputName(`data.resourcenamingtool_context.this.value, { resource_type = "azurerm_resource_group" }`), "rg-payroll-prd-we")
}

func TestAccName_overrideReplacesComponent(t *testing.T) {
	runName(t, defaults+outputName(`data.resourcenamingtool_context.this.value, { environment = { fullname = "development", shortcode = "dev" } }`), "rg-payroll-dev-we")
}

func TestAccName_emptyStringClears(t *testing.T) {
	runName(t, defaults+outputName(`data.resourcenamingtool_context.this.value, { resource_type = "with_instance", instance = "" }`), "payroll")
}

func TestAccName_handWrittenLayer(t *testing.T) {
	runName(t, outputName(`{ resource_type = "x", patterns = { x = "{basename}[-{instance}]" }, basename = "app" }`), "app")
}

func TestAccName_unknownOverride(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: factories(),
		Steps: []resource.TestStep{{
			Config: defaults + `
resource "terraform_data" "late" {
  input = "hr"
}
` + outputName(`data.resourcenamingtool_context.this.value, { basename = terraform_data.late.output }`),
			ConfigPlanChecks:  resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectUnknownOutputValue("name")}},
			ConfigStateChecks: []statecheck.StateCheck{statecheck.ExpectKnownOutputValue("name", knownvalue.StringExact("rg-hr-prd-we"))},
		}},
	})
}

func TestAccName_errorNamesTheProblem(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: factories(),
		Steps: []resource.TestStep{{
			Config:      defaults + outputName(`data.resourcenamingtool_context.this.value, { environment = "dev" }`),
			ExpectError: regexp.MustCompile(`no\s+short\s+value`),
		}},
	})
}

// A null argument must fail loudly on both tools, never give a null name.
func TestAccName_nullOverride(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: factories(),
		Steps: []resource.TestStep{{
			Config: defaults + `
variable "extra" {
  type    = map(string)
  default = null
}
` + outputName(`data.resourcenamingtool_context.this.value, var.extra`),
			ExpectError: regexp.MustCompile(`must\s+not\s+be\s+null`),
		}},
	})
}
