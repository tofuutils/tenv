---
id: environment-variables
title: Environment variables
sidebar_label: Environment variables
---

**tenv** commands support global environment variables and variables by tool for: [OpenTofu](https://opentofu.org), [Terraform](https://www.terraform.io/), [TerraGrunt](https://terragrunt.gruntwork.io/) and [Atmos](https://atmos.tools).

### Global tenv environment variables {/* #tenv-vars */}

#### `TENV_ARCH`

String (Default: current tenv binaries architecture)

Allows overriding the default architecture for binaries downloaded during installation.

`tenv <tool>` subcommands `detect`, `install` and `use` support a `--arch`, `-a` flag.

#### `TENV_AUTO_INSTALL`

String (Default: false)

If set to true, **tenv** automatically installs missing tool versions.

`tenv <tool>` subcommands `detect` and `use` support a `--install`, `-i` enabling flag, and a `--no-install`, `-n` disabling flag.

#### `TENV_FORCE_REMOTE`

String (Default: false)

If set to true, **tenv** skips the local check during version detection and verifies compatibility against the remote list.

`tenv <tool>` subcommands `detect` and `use` support a `--force-remote`, `-f` flag.

#### `TENV_GITHUB_TOKEN`

String (Default: "")

Allows specifying a GitHub token to increase the [GitHub rate limits for the REST API](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api). Useful because OpenTofu, Terragrunt and Atmos binaries are downloaded from GitHub repositories.

`tenv tofu` and `tenv tg` subcommands `detect`, `install`, `list-remote` and `use` support a `--github-token`, `-t` flag.

#### `TENV_GITHUB_APP_ID`

String (Default: "")

The numeric ID of a [GitHub App](https://docs.github.com/en/apps/creating-github-apps/about-creating-github-apps/about-creating-github-apps). When set (and `TENV_GITHUB_TOKEN` is not), **tenv** generates a short-lived installation access token from the App credentials and uses it as the bearer token for GitHub API calls. This is useful in CI systems (e.g. Atlantis) that already authenticate via a GitHub App, and raises the rate limit to 15,000 requests/hour per installation. Requires one of `TENV_GITHUB_APP_PEM` or `TENV_GITHUB_APP_PEM_FILE` to also be set.

#### `TENV_GITHUB_APP_INSTALLATION_ID`

String (Default: "")

The numeric installation ID of the GitHub App. Optional: when omitted, **tenv** auto-discovers it by querying the App's installations with the App JWT and using the first one returned. Set it explicitly when the App has more than one installation. Only used when `TENV_GITHUB_APP_ID` is set.

#### `TENV_GITHUB_APP_PEM`

String (Default: "")

The GitHub App's RSA private key as an inline PEM string. Alternative to `TENV_GITHUB_APP_PEM_FILE`; takes precedence over it when both are set. Only used when `TENV_GITHUB_APP_ID` is set.

#### `TENV_GITHUB_APP_PEM_FILE`

String (Default: "")

Path to a file containing the GitHub App's RSA private key in PEM format. Alternative to `TENV_GITHUB_APP_PEM`. Only used when `TENV_GITHUB_APP_ID` is set.

#### `TENV_QUIET`

String (Default: false)

If set to true **tenv** disables unnecessary output (including log level forced to off).

`tenv` subcommands support a `--quiet`, `-q` flag.

#### `TENV_LOG`

String (Default: "warn")

Sets the **tenv** log level (possibilities sorted by decreasing verbosity: "trace", "debug", "info", "warn", "error", "off").

`tenv` supports a `--verbose`, `-v` flag which sets the log level to "trace".

#### `TENV_REMOTE_CONF`

String (Default: `${TENV_ROOT}/remote.yaml`)

The path to a YAML file for [advanced remote configuration](technical-details.md#advanced-remote-configuration) (used to call an artifact mirror).

`tenv <tool>` subcommands `detect`, `install`, `list-remote` and `use` support a `--remote-conf`, `-c` flag.

#### `TENV_ROOT`

String (Default: `${HOME}/.tenv`)

The path to a directory where the local OpenTofu versions, Terraform versions, Terragrunt versions, and tenv configuration files are stored.

`tenv` supports a `--root-path`, `-r` flag.

#### `TENV_SKIP_LAST_USE`

String (Default: false)

If set to true, **tenv** disables tracking of the last use date for installed versions. It avoids a warning message when **tenv** is installed as the root user and run by a normal user, by skipping writes to `last-use.txt`. This leads to incorrect selection with the `not-used-for` and `not-used-since` behaviors of `tenv uninstall`.

#### `TENV_VALIDATION`

String (Default: signature)

Sets the **tenv** validation mode. Known values are "signature" (check SHA256 and its signature, see [signature support](technical-details.md#signature-support)), "sha" (only check SHA256), "none" (no validation).

#### `GITHUB_ACTIONS`

String (Default: false)

If set to true, **tenv** proxies expose the proxied output `stdout`, `stderr`, and `exitcode` by writing them into GITHUB_OUTPUT in [multiline format](https://docs.github.com/en/actions/using-workflows/workflow-commands-for-github-actions#multiline-strings). GitHub Actions sets it (see [default environment variables](https://docs.github.com/en/actions/learn-github-actions/variables#default-environment-variables)).

#### `GITHUB_OUTPUT`

String (Default: "")

Path to a file where proxied output is written. Needed when GITHUB_ACTIONS is set to true.

#### `GITHUB_PATH`

String (Default: "")

Path to a file where `tenv update-path` writes the tenv directory location. Used when GITHUB_ACTIONS is set to true.

### OpenTofu environment variables {/* #tofu-env-vars */}

#### `TOFUENV_AGNOSTIC_PROXY`

String (Default: false)

Switch `tofu` proxy to an agnostic proxy (behaves like `tf`, see [resolution order](technical-details.md#project-binaries)).

#### `TOFUENV_ARCH`

Same as TENV_ARCH (compatibility with [tofuenv](https://github.com/tofuutils/tofuenv)).

#### `TOFUENV_AUTO_INSTALL`

Same as TENV_AUTO_INSTALL (compatibility with [tofuenv](https://github.com/tofuutils/tofuenv)).

##### Example 1
Use OpenTofu version 1.6.1, which is not installed, with auto installation disabled:

```console
$ tenv use 1.6.1
Written 1.6.1 in /home/dvaumoron/.tenv/OpenTofu/version
```

##### Example 2
Use OpenTofu version 1.6.0, which is not installed, with auto installation enabled:

```console
$ TOFUENV_AUTO_INSTALL=true tenv tofu use 1.6.0
Installing OpenTofu 1.6.0
Fetching release information from https://api.github.com/repos/opentofu/opentofu/releases/tags/v1.6.0
Downloading https://github.com/opentofu/opentofu/releases/download/v1.6.0/tofu_1.6.0_linux_amd64.zip
Downloading https://github.com/opentofu/opentofu/releases/download/v1.6.0/tofu_1.6.0_SHA256SUMS
Downloading https://github.com/opentofu/opentofu/releases/download/v1.6.0/tofu_1.6.0_SHA256SUMS.sig
Downloading https://github.com/opentofu/opentofu/releases/download/v1.6.0/tofu_1.6.0_SHA256SUMS.pem
Installation of OpenTofu 1.6.0 successful
Written 1.6.0 in /home/dvaumoron/.tenv/OpenTofu/version
```

#### `TOFUENV_FORCE_REMOTE`

Same as TENV_FORCE_REMOTE.

#### `TOFUENV_INSTALL_MODE`

String (the default depends on TOFUENV_REMOTE: "api" when unchanged, "direct" otherwise)

- "api" install mode retrieves download URL of OpenTofu from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (TOFUENV_REMOTE must comply with it).
- "direct" install mode generate download URL of OpenTofu based on TOFUENV_REMOTE.
- "mirror" install mode generate download url with TOFUENV_URL_TEMPLATE (as specified in [TofuDL mirror specification](https://github.com/opentofu/tofudl/blob/main/MIRROR-SPECIFICATION.md))

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TOFUENV_LIST_MODE`

String (the default depends on TOFUENV_LIST_URL: "api" when unchanged, "html" otherwise)

- "api" list mode retrieves information of OpenTofu releases from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (TOFUENV_LIST_URL must comply with it).
- "html" list mode extracts information of OpenTofu releases from parsing an html page at TOFUENV_LIST_URL.
- "mirror" list mode retrieves information of OpenTofu releases at TOFUENV_LIST_URL as [TofuDL Mirroring format](https://get.opentofu.org/tofu/api.json)

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TOFUENV_LIST_URL`

String (Default: copy TOFUENV_REMOTE, default is overloaded by "https://get.opentofu.org/tofu/api.json" when TOFUENV_LIST_MODE is "mirror")

Allows overriding the remote URL only for the releases listing.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TOFUENV_OPENTOFU_PGP_KEY`

String (Default: "")

Allows specifying a local file path or URL to OpenTofu PGP public key. If a URL is provided (starting with "http://" or "https://"), the key will be downloaded from that URL. If a local file path is provided, the key will be read from that location. If not set, the key will be downloaded from the default URL (https://get.opentofu.org/opentofu.asc).

`tenv tofu` subcommands `detect`, `install` and `use` support a `--key-file`, `-k` flag.

#### `TOFUENV_REMOTE`

String (Default: https://api.github.com/repos/opentofu/opentofu/releases)

URL to install OpenTofu, when TOFUENV_REMOTE differs from its default value, TOFUENV_INSTALL_MODE is set to "direct" and TOFUENV_LIST_MODE is set to "html" (assumes artifact proxy usage).

`tenv tofu` subcommands `detect`, `install`, `list-remote` and `use` support a `--remote-url`, `-u` flag.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TOFUENV_REMOTE_PASSWORD`

String (Default: "")

Can be used with TOFUENV_REMOTE_USER to specify HTTP basic auth when the same credentials are used with TOFUENV_REMOTE and TOFUENV_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TOFUENV_REMOTE_USER`

String (Default: "")

Can be used with TOFUENV_REMOTE_PASSWORD to specify HTTP basic auth when the same credentials are used with TOFUENV_REMOTE and TOFUENV_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TOFUENV_ROOT`

Same as TENV_ROOT (compatibility with [tofuenv](https://github.com/tofuutils/tofuenv)).

#### `TOFUENV_URL_TEMPLATE`

String (Default: `https://github.com/opentofu/opentofu/releases/download/v{{ .Version }}/{{ .Artifact }}`)

Used when TOFUENV_INSTALL_MODE is "mirror" (see [TofuDL mirror specification](https://github.com/opentofu/tofudl/blob/main/MIRROR-SPECIFICATION.md)).

#### `TOFUENV_GITHUB_TOKEN`

Same as TENV_GITHUB_TOKEN (compatibility with [tofuenv](https://github.com/tofuutils/tofuenv)).

#### `TOFUENV_TOFU_DEFAULT_CONSTRAINT`

String (Default: "")

If set, this variable overrides OpenTofu default constraint, specified in the `${TENV_ROOT}/OpenTofu/constraint` file.

#### `TOFUENV_TOFU_DEFAULT_VERSION`

String (Default: "")

If set, this variable overrides OpenTofu fallback version, specified in the `${TENV_ROOT}/OpenTofu/version` file.

#### `TOFUENV_TOFU_VERSION`

String (Default: "")

If set, this variable overrides OpenTofu version, specified in [`.opentofu-version`](version-files.md#opentofu-version-files) files.

`tenv tofu` subcommands `install` and `detect` also respect this variable.

e.g. with:

```console
$ tofu version
OpenTofu v1.6.1
on linux_amd64
```

then:

```console
$ TOFUENV_TOFU_VERSION=1.6.0 tofu version
OpenTofu v1.6.0
on linux_amd64
```

### Terraform environment variables {/* #tf-env-vars */}

#### `TFENV_AGNOSTIC_PROXY`

String (Default: false)

Switch `terraform` proxy to an agnostic proxy (behaves like `tf`, see [resolution order](technical-details.md#project-binaries)).

#### `TFENV_ARCH`

Same as TENV_ARCH (compatibility with [tfenv](https://github.com/tfutils/tfenv)).

#### `TFENV_AUTO_INSTALL`

Same as TENV_AUTO_INSTALL (compatibility with [tfenv](https://github.com/tfutils/tfenv)).

#### `TFENV_FORCE_REMOTE`

Same as TENV_FORCE_REMOTE.

#### `TFENV_HASHICORP_PGP_KEY`

Allows specifying a local file path or URL to HashiCorp PGP public key. If a URL is provided (starting with "http://" or "https://"), the key will be downloaded from that URL. If a local file path is provided, the key will be read from that location. If not set, the key will be downloaded from the default URL (https://www.hashicorp.com/.well-known/pgp-key.txt).

`tenv tf` subcommands `detect`, `install` and `use` support a `--key-file`, `-k` flag.

#### `TFENV_INSTALL_MODE`

String (Default: "api")

- "api" install mode retrieves download URL of Terraform from [HashiCorp Release API](https://releases.hashicorp.com/docs/api/v1) (TFENV_REMOTE must comply with it).
- "direct" install mode generate download URL of Terraform based on TFENV_REMOTE.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TFENV_LIST_MODE`

String (the default depends on TFENV_LIST_URL: "api" when unchanged, "html" otherwise)

- "api" list mode retrieves information of Terraform releases from [HashiCorp Release API](https://releases.hashicorp.com/docs/api/v1) (TFENV_LIST_URL must comply with it).
- "html" list mode extracts information of Terraform releases from parsing an html page in TFENV_LIST_URL.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TFENV_LIST_URL`

String (Default: copy TFENV_REMOTE)

Allows overriding the remote URL only for the releases listing.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TFENV_REMOTE`

String (Default: https://releases.hashicorp.com)

URL to install Terraform, changing it assumes artifact proxy use (TFENV_LIST_URL copy it, and if it differs from its default value, TFENV_LIST_MODE is set to "html", because an artifact proxy usage will not disturb the retrieving of index.json for a release, but will freeze the json list of releases).

`tenv tf` subcommands `detect`, `install`, `list-remote` and `use` support a `--remote-url`, `-u` flag.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TFENV_REMOTE_PASSWORD`

String (Default: "")

Can be used with TFENV_REMOTE_USER to specify HTTP basic auth when the same credentials are used with TFENV_REMOTE and TFENV_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TFENV_REMOTE_USER`

String (Default: "")

Can be used with TFENV_REMOTE_PASSWORD to specify HTTP basic auth when the same credentials are used with TFENV_REMOTE and TFENV_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TFENV_ROOT`

Same as TENV_ROOT (compatibility with [tfenv](https://github.com/tfutils/tfenv)).

#### `TFENV_TERRAFORM_DEFAULT_CONSTRAINT`

String (Default: "")

If set, this variable overrides Terraform default constraint, specified in the `${TENV_ROOT}/Terraform/constraint` file.

#### `TFENV_TERRAFORM_DEFAULT_VERSION`

String (Default: "")

If set, this variable overrides Terraform fallback version, specified in the `${TENV_ROOT}/Terraform/version` file.

#### `TFENV_TERRAFORM_VERSION`

String (Default: "")

If set, this variable overrides Terraform version, specified in [`.terraform-version`](version-files.md#terraform-version-files) files.

`tenv tf` subcommands `install` and `detect` also respect this variable.

e.g. with:

```console
$ terraform version
Terraform v1.7.2
on linux_amd64
```

then:

```console
$ TFENV_TERRAFORM_VERSION=1.7.0 terraform version
Terraform v1.7.0
on linux_amd64

Your version of Terraform is out of date! The latest version
is 1.7.2. You can update by downloading from https://www.terraform.io/downloads.html
```

### Terragrunt environment variables {/* #tg-env-vars */}

#### `TG_INSTALL_MODE`

String (the default depends on TG_REMOTE: "api" when unchanged, "direct" otherwise)

- "api" install mode retrieves download URL of Terragrunt from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (TG_REMOTE must comply with it).
- "direct" install mode generate download URL of Terragrunt based on TG_REMOTE.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TG_LIST_MODE`

String (the default depends on TG_LIST_URL: "api" when unchanged, "html" otherwise)

- "api" list mode retrieves information of Terragrunt releases from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (TG_LIST_URL must comply with it).
- "html" list mode extracts information of Terragrunt releases from parsing an html page in TG_LIST_URL.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TG_LIST_URL`

String (Default: copy TG_REMOTE)

Allows overriding the remote URL only for the releases listing.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TG_REMOTE`

String (Default: https://api.github.com/repos/gruntwork-io/terragrunt/releases)

URL to install Terragrunt, when TG_REMOTE differs from its default value, TG_INSTALL_MODE is set to "direct" and TG_LIST_MODE is set to "html" (assumes artifact proxy usage).

`tenv tg` subcommands `detect`, `install`, `list-remote` and `use` support a `--remote-url`, `-u` flag.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TG_REMOTE_PASSWORD`

String (Default: "")

Can be used with TG_REMOTE_USER to specify HTTP basic auth when the same credentials are used with TG_REMOTE and TG_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TG_REMOTE_USER`

String (Default: "")

Can be used with TG_REMOTE_PASSWORD to specify HTTP basic auth when the same credentials are used with TG_REMOTE and TG_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TG_DEFAULT_CONSTRAINT`

String (Default: "")

If set, this variable overrides Terragrunt default constraint, specified in the `${TENV_ROOT}/Terragrunt/constraint` file.

#### `TG_DEFAULT_VERSION`

String (Default: "")

If set, this variable overrides Terragrunt fallback version, specified in the `${TENV_ROOT}/Terragrunt/version` file.

#### `TG_VERSION`

String (Default: "")

If set, this variable overrides Terragrunt version, specified in [`.terragrunt-version`](version-files.md#terragrunt-version-files) files.

`tenv tg` subcommands `install` and `detect` also respect this variable.

e.g. with:

```console
$ terragrunt -v
terragrunt version v0.55.1
```

then:

```console
$ TG_VERSION=0.54.1 terragrunt -v
terragrunt version v0.54.1
```

### Terramate environment variables {/* #tm-env-vars */}

#### `TM_INSTALL_MODE`

String (the default depends on TM_REMOTE: "api" when unchanged, "direct" otherwise)

- "api" install mode retrieves download URL of Terramate from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (TM_REMOTE must comply with it).
- "direct" install mode generate download URL of Terramate based on TM_REMOTE.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TM_LIST_MODE`

String (the default depends on TM_LIST_URL: "api" when unchanged, "html" otherwise)

- "api" list mode retrieves information of Terramate releases from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (TM_LIST_URL must comply with it).
- "html" list mode extracts information of Terramate releases from parsing an html page in TM_LIST_URL.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TM_LIST_URL`

String (Default: copy TM_REMOTE)

Allows overriding the remote URL only for the releases listing.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TM_REMOTE`

String (Default: https://api.github.com/repos/terramate-io/terramate/releases)

URL to install Terramate, when TM_REMOTE differs from its default value, TM_INSTALL_MODE is set to "direct" and TM_LIST_MODE is set to "html" (assumes artifact proxy usage).

`tenv tm` subcommands `detect`, `install`, `list-remote` and `use` support a `--remote-url`, `-u` flag.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `TM_REMOTE_PASSWORD`

String (Default: "")

Can be used with TM_REMOTE_USER to specify HTTP basic auth when the same credentials are used with TM_REMOTE and TM_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TM_REMOTE_USER`

String (Default: "")

Can be used with TM_REMOTE_PASSWORD to specify HTTP basic auth when the same credentials are used with TM_REMOTE and TM_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `TM_DEFAULT_CONSTRAINT`

String (Default: "")

If set, this variable overrides Terramate default constraint, specified in the `${TENV_ROOT}/Terramate/constraint` file.

#### `TM_DEFAULT_VERSION`

String (Default: "")

If set, this variable overrides Terramate fallback version, specified in the `${TENV_ROOT}/Terramate/version` file.

#### `TM_VERSION`

String (Default: "")

If set, this variable overrides Terramate version, specified in [`.terramate-version`](version-files.md#terramate-version-files) files.

`tenv tm` subcommands `install` and `detect` also respect this variable.

e.g. with:

```console
$ terramate version
0.13.0
```

then:

```console
$ TM_VERSION=0.12.0 terramate version
0.12.0
```

### Atmos environment variables {/* #atmos-env-vars */}

#### `ATMOS_INSTALL_MODE`

String (the default depends on ATMOS_REMOTE: "api" when unchanged, "direct" otherwise)

- "api" install mode retrieves download URL of Atmos from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (ATMOS_REMOTE must comply with it).
- "direct" install mode generate download URL of Atmos based on ATMOS_REMOTE.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `ATMOS_LIST_MODE`

String (the default depends on ATMOS_LIST_URL: "api" when unchanged, "html" otherwise)

- "api" list mode retrieves information of Atmos releases from [GitHub REST API](https://docs.github.com/en/rest?apiVersion=2022-11-28) (ATMOS_LIST_URL must comply with it).
- "html" list mode extracts information of Atmos releases from parsing an html page in ATMOS_LIST_URL.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `ATMOS_LIST_URL`

String (Default: copy ATMOS_REMOTE)

Allows overriding the remote URL only for the releases listing.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `ATMOS_REMOTE`

String (Default: https://api.github.com/repos/cloudposse/atmos/releases)

URL to install Atmos when ATMOS_REMOTE differs from its default value, ATMOS_INSTALL_MODE is set to "direct" and ATMOS_LIST_MODE is set to "html" (assumes artifact proxy usage).

`tenv atmos` subcommands `detect`, `install`, `list-remote` and `use` support a `--remote-url`, `-u` flag.

See [advanced remote configuration](technical-details.md#advanced-remote-configuration) for more details.

#### `ATMOS_REMOTE_PASSWORD`

String (Default: "")

Can be used with ATMOS_REMOTE_USER to specify HTTP basic auth when the same credentials are used with ATMOS_REMOTE and ATMOS_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `ATMOS_REMOTE_USER`

String (Default: "")

Can be used with ATMOS_REMOTE_PASSWORD to specify HTTP basic auth when the same credentials are used with ATMOS_REMOTE and ATMOS_LIST_URL (instead of `https://user:password@host.org` URL format).

#### `ATMOS_DEFAULT_CONSTRAINT`

String (Default: "")

If set, this variable overrides Atmos default constraint, specified in the `${TENV_ROOT}/Atmos/constraint` file.

#### `ATMOS_DEFAULT_VERSION`

String (Default: "")

If set, this variable overrides Atmos fallback version, specified in the `${TENV_ROOT}/Atmos/version` file.

#### `ATMOS_VERSION`

String (Default: "")

If set, this variable overrides Atmos version, specified in [`.atmos-version`](version-files.md#atmos-version-files) files.

`tenv atmos` subcommands `install` and `detect` also respect this variable.

e.g. with:

```console
$ atmos version
👽 Atmos v1.72.0 on linux/amd64

```

then:

```console
$ ATMOS_VERSION=1.70 atmos version
👽 Atmos v1.70.0 on linux/amd64
```
