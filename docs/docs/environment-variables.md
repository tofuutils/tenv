---
id: environment-variables
title: Environment Variables
sidebar_label: Environment Variables
---

# Environment Variables

**tenv** commands support global environment variables and variables by tool.

## Global tenv environment variables

### TENV_ARCH

String (Default: current tenv binaries architecture)

Allow to override the default architecture for binaries downloading during installation.

### TENV_AUTO_INSTALL

String (Default: false)

If set to true **tenv** will automatically install missing tool versions needed.

### TENV_FORCE_REMOTE

String (Default: false)

If set to true **tenv** detection of needed version will skip local check and verify compatibility on remote list.

### TENV_GITHUB_TOKEN

String (Default: "")

Allow to specify a GitHub token to increase GitHub Rate limits for the REST API.

### TENV_GITHUB_APP_ID

String (Default: "")

The numeric ID of a [GitHub App](https://docs.github.com/en/apps/creating-github-apps/about-creating-github-apps/about-creating-github-apps).

### TENV_GITHUB_APP_INSTALLATION_ID

String (Default: "")

The numeric installation ID of the GitHub App.

### TENV_GITHUB_APP_PEM

String (Default: "")

The GitHub App's RSA private key as an inline PEM string.

### TENV_GITHUB_APP_PEM_FILE

String (Default: "")

Path to a file containing the GitHub App's RSA private key in PEM format.

### TENV_QUIET

String (Default: false)

If set to true **tenv** disable unnecessary output.

### TENV_LOG

String (Default: "warn")

Set **tenv** log level.

### TENV_REMOTE_CONF

String (Default: `${TENV_ROOT}/remote.yaml`)

The path to a yaml file for advanced remote configuration.

### TENV_ROOT

String (Default: `${HOME}/.tenv`)

The path to a directory where the local OpenTofu versions exist.

### TENV_SKIP_LAST_USE

String (Default: false)

If set to true **tenv** disable tracking of last use date.

### TENV_VALIDATION

String (Default: "signature")

Set **tenv** validation, known values are "signature", "sha", "none".

### GITHUB_ACTIONS

String (Default: false)

If set to true **tenv** proxies exposes proxied output.

### GITHUB_OUTPUT

String (Default: "")

Needed when GITHUB_ACTIONS is set to true.

### GITHUB_PATH

String (Default: "")

Used by `tenv update-path` when GITHUB_ACTIONS is set to true.

## OpenTofu environment variables

### TOFUENV_AGNOSTIC_PROXY

String (Default: false)

Switch `tofu` proxy to an agnostic proxy.

### TOFUENV_ARCH

Same as TENV_ARCH.

### TOFUENV_AUTO_INSTALL

Same as TENV_AUTO_INSTALL.

### TOFUENV_FORCE_REMOTE

Same as TENV_FORCE_REMOTE.

### TOFUENV_INSTALL_MODE

String (the default depend on TOFUENV_REMOTE)

- "api" install mode retrieve download url from Github REST API
- "direct" install mode generate download url based on TOFUENV_REMOTE
- "mirror" install mode generate download url with TOFUENV_URL_TEMPLATE

### TOFUENV_LIST_MODE

String (the default depend on TOFUENV_LIST_URL)

- "api" list mode retrieve information from Github REST API
- "html" list mode extract information from parsing an html page
- "mirror" list mode retrieve information as TofuDL Mirroring format

### TOFUENV_LIST_URL

String (Default: copy TOFUENV_REMOTE)

Allow to override the remote url only for the releases listing.

### TOFUENV_OPENTOFU_PGP_KEY

String (Default: "")

Allow to specify a local file path or URL to OpenTofu PGP public key.

### TOFUENV_REMOTE

String (Default: https://api.github.com/repos/opentofu/opentofu/releases)

URL to install OpenTofu.

### TOFUENV_REMOTE_PASSWORD

String (Default: "")

Could be used with TOFUENV_REMOTE_USER to specify HTTP basic auth.

### TOFUENV_REMOTE_USER

String (Default: "")

Could be used with TOFUENV_REMOTE_PASSWORD to specify HTTP basic auth.

### TOFUENV_ROOT

Same as TENV_ROOT.

### TOFUENV_URL_TEMPLATE

String (Default: `https://github.com/opentofu/opentofu/releases/download/v{{ .Version }}/{{ .Artifact }}`)

Used when TOFUENV_INSTALL_MODE is "mirror".

### TOFUENV_GITHUB_TOKEN

Same as TENV_GITHUB_TOKEN.

### TOFUENV_TOFU_DEFAULT_CONSTRAINT

String (Default: "")

If not empty string, this variable overrides OpenTofu default constraint.

### TOFUENV_TOFU_DEFAULT_VERSION

String (Default: "")

If not empty string, this variable overrides OpenTofu fallback version.

### TOFUENV_TOFU_VERSION

String (Default: "")

If not empty string, this variable overrides OpenTofu version.

## Terraform environment variables

Same structure as OpenTofu variables, prefixed with TFENV_.

### TFENV_AGNOSTIC_PROXY

### TFENV_ARCH

### TFENV_AUTO_INSTALL

### TFENV_FORCE_REMOTE

### TFENV_HASHICORP_PGP_KEY

### TFENV_INSTALL_MODE

### TFENV_LIST_MODE

### TFENV_LIST_URL

### TFENV_REMOTE

### TFENV_REMOTE_PASSWORD

### TFENV_REMOTE_USER

### TFENV_ROOT

### TFENV_TERRAFORM_DEFAULT_CONSTRAINT

### TFENV_TERRAFORM_DEFAULT_VERSION

### TFENV_TERRAFORM_VERSION