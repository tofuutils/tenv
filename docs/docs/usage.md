---
id: usage
title: Usage
sidebar_label: Usage
---

# Usage

**tenv** supports OpenTofu, Terraform, Terragrunt, Terramate and Atmos. To manage each binary you can use `tenv <tool> <command>`.

| tool (alias)        | env vars                   | description                                    |
| ------------------- | -------------------------- | ---------------------------------------------- |
| `tofu` (`opentofu`) | [TOFUENV_](#tofu-env-vars) | [OpenTofu](https://opentofu.org)               |
| `tf` (`terraform`)  | [TFENV_](#tf-env-vars)     | [Terraform](https://www.terraform.io/)         |
| `tg` (`terragrunt`) | [TG_](#tg-env-vars)        | [Terragrunt](https://terragrunt.gruntwork.io/) |
| `tm` (`terramate`)  | [TM_](#tm-env-vars)        | [Terramate](https://terramate.io/)             |
| `at` (`atmos`)      | [ATMOS_](#atmos-env-vars)  | [Atmos](https://atmos.tools)                   |

Without subcommand `tenv` displays interactive menus to manage tools and their versions.

## tenv tool install [version]

Install a requested version of the tool (into `TENV_ROOT` directory from `<TOOL>_REMOTE` url).

Without a parameter, the version to use is resolved automatically (see resolution order in [tools description](#technical-details), with `latest` as default in place of `latest-allowed`).

If a parameter is passed, available options include:

- an exact Semver 2.0.0 version string to install
- a version constraint string
- `latest`, `latest-stable` or `latest-pre`
- `latest:<re>` or `min:<re>`
- `latest-allowed` or `min-required`

```console
tenv tofu install
tenv tofu install 1.6.0-beta5
tenv tf install "~> 1.6.0"
tenv tf install latest-pre
tenv tg install latest
tenv atmos install "~> 1.70"
```

## tenv tool use [version]

Switch the default tool version to use.

`tenv <tool> use` has a `--working-dir`, `-w` flag to write a version file in working directory.

## tenv tool detect

Detect the used version of tool for the working directory.

## tenv tool reset

Reset used version of tool (remove `TENV_ROOT/<TOOL>/version` file).

## tenv tool uninstall [version]

Uninstall versions of the tool.

## tenv tool list

List installed tool versions.

`tenv <tool> list` has a `--descending`, `-d` flag.

## tenv tool list-remote

List installable tool versions.

`tenv <tool> list-remote` has a `--descending`, `-d` flag and a `--stable`, `-s` flag.

## tenv tool constraint [expression]

Set or reset a default constraint expression for the tool.

## tenv help [command]

Help about any command.

## tenv update-path

Display PATH updated with tenv directory location first.

## tenv version

Display tenv current version.