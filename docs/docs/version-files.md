---
id: version-files
title: Version Files
sidebar_label: Version Files
---

# Version Files

tenv uses version files to track the default version of each tool in a project.

## .opentofu-version

Contains the OpenTofu version to use.

## .terraform-version

Contains the Terraform version to use.

## .terragrunt-version

Contains the Terragrunt version to use.

## .terramate-version

Contains the Terramate version to use.

## version file location

Version files are located in `TENV_ROOT/<TOOL>/version`.

## version file format

Version files contain a single version string, for example:

```text
1.6.1
```

## Commands

#### tenv tool use [version]

Switch the default tool version to use and optionally write a version file in the working directory using the `--working-dir` or `-w` flag.

#### tenv tool detect

Detect the used version of tool for the working directory.

#### tenv tool reset

Reset used version of tool (remove `TENV_ROOT/<TOOL>/version` file).