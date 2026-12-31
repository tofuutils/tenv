---
id: version-files
title: Version files
sidebar_label: Version files
---

### Default version file {/* #default-version-file */}

The `TENV_ROOT/<TOOL>/version` file is the tool default version, used when no project-specific or user-specific version is found. It can be written with `tenv <tool> use`.

### OpenTofu version files {/* #opentofu-version-files */}

If you put a `.opentofu-version` file in the working directory, one of its parent directories, or the user home directory, **tenv** detects it and uses the version written in it.
Note that TOFUENV_TOFU_VERSION can be used to override version specified by `.opentofu-version` file.

Recognizes the same values as `tenv tofu use` command.

See [required_version](https://opentofu.org/docs/language/settings#specifying-a-required-opentofu-version) docs.

### Terraform version files {/* #terraform-version-files */}

If you put a `.terraform-version` or `.tfswitchrc` file in the working directory, one of its parent directories, or the user home directory, **tenv** detects it and uses the version written in it.
Note that TFENV_TERRAFORM_VERSION can be used to override version specified by those files.

Recognizes the same values as `tenv tf use` command.

See [required_version](https://developer.hashicorp.com/terraform/language/block/terraform#required_version) docs.

### Terragrunt version files {/* #terragrunt-version-files */}

If you put a `.terragrunt-version` or a `.tgswitchrc` file in the working directory, one of its parent directories, or the user home directory, **tenv** detects it and uses the version written in it. **tenv** also detects a `version` field in a `.tgswitch.toml` in the same places.
Note that TG_VERSION can be used to override version specified by those files.

Recognizes the same values as `tenv tg use` command.

### terragrunt.hcl or root.hcl file {/* #terragrunt-hcl-file */}

[Terragrunt now recommends](https://terragrunt.gruntwork.io/docs/migrate/migrating-from-root-terragrunt-hcl/) using `root.hcl` instead of `terragrunt.hcl` as the root configuration file name.

If a `terragrunt.hcl`, `root.hcl`, or their `.json` equivalents exist in the working directory, a parent directory, or the user home directory, **tenv** will read constraints from the `terraform_version_constraint` or `terragrunt_version_constraint` field (depending on proxy or subcommand used).

If both `root.hcl` and `terragrunt.hcl` (or their `.json` versions) are present, `terragrunt.hcl` takes precedence.

### Terramate version files {/* #terramate-version-files */}

If you put a `.terramate-version` file in the working directory, one of its parent directories, or the user home directory, **tenv** detects it and uses the version written in it.
Note that TM_VERSION can be used to override version specified by those files.

Recognizes the same values as `tenv tm use` command.

### Atmos version files {/* #atmos-version-files */}

If you put a `.atmos-version` file in the working directory, one of its parent directories, or the user home directory, **tenv** detects it and uses the version written in it.
Note that ATMOS_VERSION can be used to override version specified by those files.

Recognizes the same values as `tenv atmos use` command.

### required_version {/* #required_version */}

The `latest-allowed` and `min-required` strategies scan through your IAC files (see list in [project binaries](technical-details.md#project-binaries)) and identify a version conforming to the constraint in the relevant files. They fallback to `latest` when no IAC files and no default constraint are found, and can optionally be used with a default constraint as detailed in [project binaries](technical-details.md#project-binaries).

Hidden files (name starting with a dot, like `.terraform.tf` or the `._main.tf` files macOS can leave behind) are ignored during the scan, as Terraform and OpenTofu do.

Currently the format for [Terraform required_version](https://developer.hashicorp.com/terraform/language/block/terraform#required_version) and [OpenTofu required_version](https://opentofu.org/docs/language/settings#specifying-a-required-opentofu-version) are very similar, however this may change over time, always refer to docs for the latest format specification.

example:

```HCL
version = ">= 1.2.0, < 2.0.0"
```

This would identify the latest version at or above 1.2.0 and below 2.0.0
