---
title: Install
description: Add the provider to a Terraform or OpenTofu configuration.
---

Declare the provider and initialise.

```hcl
terraform {
  required_version = ">= 1.8.0"
  required_providers {
    resourcenamingtool = {
      source  = "secotron/resourcenamingtool"
      version = "~> 2.0"
    }
  }
}
```

```bash
terraform init
```

| Requirement           | Value                                                                                                     |
| --------------------- | --------------------------------------------------------------------------------------------------------- |
| Terraform or OpenTofu | 1.8 or later                                                                                              |
| Terraform Registry    | [secotron/resourcenamingtool](https://registry.terraform.io/providers/secotron/resourcenamingtool/latest) |
| OpenTofu Registry     | listing under review                                                                                      |
| Release signing key   | `C24C62E5A13EE2A9`                                                                                        |

Each release also has a build attestation. Check a downloaded file with:

```bash
gh attestation verify <file> --repo SECOTRON/terraform-provider-resourcenamingtool
```

Next: the [quick start](quickstart.md).
