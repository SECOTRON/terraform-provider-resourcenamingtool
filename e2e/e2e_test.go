// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

// Package e2e runs the built provider under a real CLI. The in-process test
// server is shared by all aliases, so it cannot show that they stay separate.
package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const config = `
terraform {
  required_providers {
    resourcenamingtool = { source = "secotron/resourcenamingtool" }
  }
}

provider "resourcenamingtool" {
  alias      = "production"
  components = { environment = { fullname = "production" } }
}

provider "resourcenamingtool" {
  alias      = "test"
  components = { environment = { fullname = "test" } }
}

data "resourcenamingtool_context" "production" { provider = resourcenamingtool.production }
data "resourcenamingtool_context" "test" { provider = resourcenamingtool.test }

locals {
  pattern = { resource_type = "x", patterns = { x = "{environment}" } }
}

output "production" {
  value = provider::resourcenamingtool::generate_resource_name(data.resourcenamingtool_context.production.value, local.pattern)
}

output "test" {
  value = provider::resourcenamingtool::generate_resource_name(data.resourcenamingtool_context.test.value, local.pattern)
}
`

func TestAliasesStaySeparate(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("set TF_ACC=1 to run")
	}
	cli := os.Getenv("TF_ACC_TERRAFORM_PATH")
	if cli == "" {
		cli = "terraform"
	}

	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	run(t, "..", nil, "go", "build", "-o", filepath.Join(bin, "terraform-provider-resourcenamingtool"), ".")

	cliConfig := filepath.Join(dir, "cli.tfrc")
	write(t, cliConfig, fmt.Sprintf(`provider_installation {
  dev_overrides {
    "registry.terraform.io/secotron/resourcenamingtool" = %[1]q
    "registry.opentofu.org/secotron/resourcenamingtool" = %[1]q
  }
  direct {}
}
`, bin))
	write(t, filepath.Join(dir, "main.tf"), config)
	env := append(os.Environ(), "TF_CLI_CONFIG_FILE="+cliConfig)

	for i := range 5 {
		run(t, dir, env, cli, "apply", "-auto-approve", "-no-color")
		var outputs map[string]struct{ Value string }
		if err := json.Unmarshal(run(t, dir, env, cli, "output", "-json"), &outputs); err != nil {
			t.Fatal(err)
		}
		if outputs["production"].Value != "production" || outputs["test"].Value != "test" {
			t.Fatalf("run %d: %+v", i, outputs)
		}
	}
}

func run(t *testing.T, dir string, env []string, name string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.Output()
	if err != nil {
		var detail []byte
		if exit, ok := err.(*exec.ExitError); ok {
			detail = exit.Stderr
		}
		t.Fatalf("%s %v: %v\n%s%s", name, args, err, out, detail)
	}
	return out
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
