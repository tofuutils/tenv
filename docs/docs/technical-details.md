---
id: technical-details
title: Technical details
sidebar_label: Technical details
---

### Project binaries {/* #project-binaries */}

All the proxy binaries return the exit code `42` on errors that happen before the proxied command call.

### Version resolution {/* #version-resolution */}

Every tool proxy resolves the version to run with the same order:

1. the tool version environment variable (e.g. `TOFUENV_TOFU_VERSION`, `TFENV_TERRAFORM_VERSION`)
2. the tool version files (names and priority listed per tool below), searched in the working directory, then each of its parent directories up to the filesystem root, then the user home directory; the first directory containing a matching file wins, and inside a directory files are tried in the listed order
3. the tool default version environment variable (e.g. `TOFUENV_TOFU_DEFAULT_VERSION`)
4. the `${TENV_ROOT}/<TOOL>/version` default version file (written with `tenv <tool> use`)
5. the tool fallback strategy (usually `latest-allowed`), or an error when there is none

#### tofu

The `tofu` command in this project is a proxy to OpenTofu's `tofu` command managed by **tenv**.

The version resolution order is:

- TOFUENV_TOFU_VERSION environment variable
- `.opentofu-version` file
- `.tool-versions` [file](https://asdf-vm.com/manage/configuration.html#tool-versions)
- `terraform_version_constraint` from `terragrunt.hcl` file
- `terraform_version_constraint` from `terragrunt.hcl.json` file
- `terraform_version_constraint` from `root.hcl` file
- `terraform_version_constraint` from `root.hcl.json` file
- TOFUENV_TOFU_DEFAULT_VERSION environment variable
- `${TENV_ROOT}/OpenTofu/version` file (can be written with `tenv tofu use`)
- `latest-allowed`

The `latest-allowed` strategy relies on [required_version](version-files.md#required_version) from .tofu, .tofu.json, .tf or .tf.json files with a fallback to `latest` when no constraint are found. Moreover it is possible to add a default constraint with TOFUENV_TOFU_DEFAULT_CONSTRAINT environment variable or `${TENV_ROOT}/OpenTofu/constraint` file (can be written with `tenv tofu constraint`). The default constraint is added while using `latest-allowed`, `min-required` or a custom constraint. A default constraint with `latest-allowed` or `min-required` will avoid the fallback to `latest` when there are no .tf or .tf.json files.

#### terraform

The `terraform` command in this project is a proxy to HashiCorp's `terraform` command managed by **tenv**.

The version resolution order is:

- TFENV_TERRAFORM_VERSION environment variable
- `.terraform-version` file
- `.tfswitchrc` file
- `.tool-versions` [file](https://asdf-vm.com/manage/configuration.html#tool-versions)
- `terraform_version_constraint` from `terragrunt.hcl` file
- `terraform_version_constraint` from `terragrunt.hcl.json` file
- `terraform_version_constraint` from `root.hcl` file
- `terraform_version_constraint` from `root.hcl.json` file
- TFENV_TERRAFORM_DEFAULT_VERSION environment variable
- `${TENV_ROOT}/Terraform/version` file (can be written with `tenv tf use`)
- `latest-allowed`

The `latest-allowed` strategy relies on [required_version](version-files.md#required_version) from .tf or .tf.json files with a fallback to `latest` when no constraint are found. Moreover it is possible to add a default constraint with TFENV_TERRAFORM_DEFAULT_CONSTRAINT environment variable or `${TENV_ROOT}/Terraform/constraint` file (can be written with `tenv tf constraint`). The default constraint is added while using `latest-allowed`, `min-required` or a custom constraint. A default constraint with `latest-allowed` or `min-required` will avoid the fallback to `latest` when there are no .tf or .tf.json files.

#### terragrunt

The `terragrunt` command in this project is a proxy to Gruntwork's `terragrunt` command managed by **tenv**.

The version resolution order is:

- TG_VERSION environment variable
- `.terragrunt-version` file
- `.tgswitchrc` file
- `version` from `tgswitch.toml` file
- `.tool-versions` [file](https://asdf-vm.com/manage/configuration.html#tool-versions)
- `terragrunt_version_constraint` from `terragrunt.hcl` file
- `terragrunt_version_constraint` from `terragrunt.hcl.json` file
- `terragrunt_version_constraint` from `root.hcl` file
- `terragrunt_version_constraint` from `root.hcl.json` file
- TG_DEFAULT_VERSION environment variable
- `${TENV_ROOT}/Terragrunt/version` file (can be written with `tenv tg use`)
- `latest-allowed`

The `latest-allowed` strategy has no information for Terragrunt and will fallback to `latest` unless there is a default constraint. You can add a default constraint with TG_DEFAULT_CONSTRAINT environment variable or `${TENV_ROOT}/Terragrunt/constraint` file (can be written with `tenv tg constraint`). The default constraint is added while using `latest-allowed`, `min-required` or a custom constraint. A default constraint with `latest-allowed` or `min-required` will avoid the fallback to `latest`.

#### terramate

The `terramate` command in this project is a proxy to Terramate's `terramate` command managed by **tenv**.

The version resolution order is:

- TM_VERSION environment variable
- `.terramate-version` file
- TM_DEFAULT_VERSION environment variable
- `${TENV_ROOT}/Terramate/version` file (can be written with `tenv tm use`)
- `latest-allowed`

The `latest-allowed` strategy has no information for Terramate and will fallback to `latest` unless there is a default constraint. You can add a default constraint with TM_DEFAULT_CONSTRAINT environment variable or `${TENV_ROOT}/Terramate/constraint` file (can be written with `tenv tm constraint`). The default constraint is added while using `latest-allowed`, `min-required` or a custom constraint. A default constraint with `latest-allowed` or `min-required` will avoid the fallback to `latest`.

#### atmos

The `atmos` command in this project is a proxy to Cloudposse's `atmos` command managed by **tenv**.

The version resolution order is:

- ATMOS_VERSION environment variable
- `.atmos-version` file
- `.tool-versions` [file](https://asdf-vm.com/manage/configuration.html#tool-versions)
- ATMOS_DEFAULT_VERSION environment variable
- `${TENV_ROOT}/Atmos/version` file (can be written with `tenv atmos use`)
- `latest-allowed`

The `latest-allowed` strategy has no information for Atmos and will fallback to `latest`
unless there is a default constraint. You can add a default constraint with
ATMOS_DEFAULT_CONSTRAINT environment variable or `${TENV_ROOT}/Atmos/constraint` file (can
be written with `tenv atmos constraint`). The default constraint is added while using `latest-allowed`, `min-required` or a custom constraint. A default constraint with `latest-allowed` or `min-required` will avoid the fallback to `latest`.

#### tf

The `tf` command is an agnostic proxy: it launches `tofu` or `terraform` depending on the version files present, using **version files only**. Environment variables never influence `tf`: neither the tool choice nor the version to run (`TOFUENV_TOFU_VERSION` and `TFENV_TERRAFORM_VERSION` only affect the `tofu` and `terraform` proxies).

The tool selection happens in two passes:

1. search the **OpenTofu** version files across the whole [search path](#version-resolution) (working directory, its parents, then the user home directory):
   - `.opentofu-version` file
   - `tofu` version from `.tool-versions` [file](https://asdf-vm.com/manage/configuration.html#tool-versions)
   - `terraform_version_constraint` from `terragrunt.hcl` file
   - `terraform_version_constraint` from `terragrunt.hcl.json` file
   - `terraform_version_constraint` from `root.hcl` file
   - `terraform_version_constraint` from `root.hcl.json` file

   any match launches `tofu` with the matched version.
2. only when no OpenTofu version file was found anywhere, search the **Terraform** version files the same way:
   - `.terraform-version` file
   - `.tfswitchrc` file
   - `terraform` version from `.tool-versions` [file](https://asdf-vm.com/manage/configuration.html#tool-versions)
   - `terraform_version_constraint` from `terragrunt.hcl` / `terragrunt.hcl.json` / `root.hcl` / `root.hcl.json` file

   any match launches `terraform` with the matched version.

When neither pass finds a version file, `tf` fails with a message and the exit code `42` (it does not fall back to `latest-allowed` like the tool proxies do).

Because the OpenTofu pass covers the whole search path before Terraform is considered, a `tofu` entry in `~/.tool-versions` takes precedence over a `.terraform-version` file in the working directory. Use the `tofu` or `terraform` proxy directly when you want to force a specific tool.

### Advanced remote configuration {/* #advanced-remote-configuration */}

This advanced configuration is meant to call an artifact mirror (like [JFrog Artifactory](https://jfrog.com/artifactory)).

The yaml file from TENV_REMOTE_CONF path can have one part for each supported proxy: `tofu`, `terraform`, `terragrunt`, `terramate` and `atmos`.

#### YAML fields description

Each part can have the following string fields: `install_mode`, `list_mode`, `list_url`, `url`, `new_base_url`, `old_base_url`, `selector` and `part`

With `install_mode` set to "direct", **tenv** skips the release information fetching and generates the download URL instead of reading them from API (overridden by `<TOOL>_INSTALL_MODE` env var).

With `list_mode` set to "html", **tenv** changes the fetching of all releases information from the API to parse the parent HTML page of the artifact location, see `selector` and `part` (overridden by `<TOOL>_LIST_MODE` env var).

`url` allows overriding the default remote URL (overridden by flag or `<TOOL>_REMOTE` env var).

`list_url` allows overriding the remote url only for the releases listing (overridden by `<TOOL>_LIST_URL` env var).

`old_base_url` and `new_base_url` are used as a url rewrite rule (if a url has the same scheme, credentials and host as the old base url, and a path under its path, it will be changed to use the new base url). An old base url without host, like `https://`, matches any host and the host is added to the path of the new base url. The query string of the original url is kept, and replaces the one of the new base url. An old base url must end with a full path segment (`https://example.com/org` does not match `https://example.com/organization`), and cannot have a query string or a fragment.

If `old_base_url` and `new_base_url` are empty, **tenv** tries to guess the right behavior based on the previous fields.

`selector` is used to gather in a list all matching HTML nodes and `part` chooses on which node part (attribute name or "#text" for inner text) a version will be extracted (selector defaults to "a" (HTML link) and part defaults to "href" (link target))

#### Examples

Those examples assume that a GitHub proxy at https://artifactory.example.com/artifactory/github has the same behavior as [JFrog Artifactory](https://jfrog.com/artifactory):

- mirror https://github.com/opentofu/opentofu/releases/download/v1.6.0/tofu_1.6.0_linux_amd64.zip at https://artifactory.example.com/artifactory/github/opentofu/opentofu/releases/download/v1.6.0/tofu_1.6.0_linux_amd64.zip.
- have at https://artifactory.example.com/artifactory/github/opentofu/opentofu/releases/download an html page with links on existing sub folder like "v1.6.0/"

Example 1: Retrieve Terraform binaries and list available releases from the mirror (TFENV_LIST_MODE is optional because TFENV_LIST_URL differs from its default (when TFENV_LIST_URL is not set, it copies TFENV_REMOTE)).

```console
TFENV_REMOTE=https://artifactory.example.com/artifactory/hashicorp
TFENV_LIST_MODE=html
```

Example 2: Retrieve Terraform binaries from the mirror and list available releases from the HashiCorp releases API.

```console
TFENV_REMOTE=https://artifactory.example.com/artifactory/hashicorp
TFENV_LIST_URL=https://releases.hashicorp.com
```

Example 1 & 2 do not need install mode (the release index.json is available in the mirror without problem), but you must create a rewrite rule from "https://releases.hashicorp.com" to "https://artifactory.example.com/artifactory/hashicorp" to obtain the correct download URLs.

Example 3: Retrieve OpenTofu binaries and list available releases from the mirror (TOFUENV_INSTALL_MODE and TOFUENV_LIST_MODE are optional because overloading TOFUENV_REMOTE already changes them).

```console
TOFUENV_REMOTE=https://artifactory.example.com/artifactory/github
TOFUENV_INSTALL_MODE=direct
TOFUENV_LIST_MODE=html
```

Example 4: Retrieve OpenTofu binaries from the mirror and list available releases from the GitHub API (TOFUENV_INSTALL_MODE is optional because overloading TOFUENV_REMOTE already set it to "direct").

```console
TOFUENV_REMOTE=https://artifactory.example.com/artifactory/github
TOFUENV_INSTALL_MODE=direct
TOFUENV_LIST_URL=https://api.github.com/repos/opentofu/opentofu/releases
```

Example 3 & 4 do not need a rewrite rule (the direct install mode builds the correct download URLs).

Example 5: Install Terragrunt directly from GitHub release downloads, bypassing the GitHub REST API to avoid rate limits without needing a GitHub token.

```console
TG_REMOTE=https://github.com
```

Pointing TG_REMOTE at https://github.com switches TG_INSTALL_MODE to "direct" and TG_LIST_MODE to "html" automatically, so `tenv tg install <version>` resolves the download URL as `https://github.com/gruntwork-io/terragrunt/releases/download/v<version>/terragrunt_<os>_<arch>` directly.

Example 1 & 4 can be merged in a remote.yaml:

```yaml
tofu:
  url: "https://artifactory.example.com/artifactory/github"
  install_mode: "direct"
  list_url: "https://api.github.com/repos/opentofu/opentofu/releases"
terraform:
  url: "https://artifactory.example.com/artifactory/hashicorp"
  list_mode: "html"
```

### Lockfile support {/* #lockfile-support */}

#### Lockfile behavior

**tenv** uses lockfiles to ensure safe concurrent operations when multiple instances are run in parallel. This prevents race conditions during installation, uninstallation, and other operations that modify the local version cache.

**Lock file location and naming:**
- Default location: `${TENV_ROOT}/{tool}.lock` (e.g., `~/.tenv/OpenTofu.lock`)
- Can be customized using the `TENV_LOCK_PATH` environment variable
- Each tool (OpenTofu, Terraform, Terragrunt, Terramate, Atmos) uses its own lock file

**Parallel execution behavior:**
When multiple **tenv** instances attempt to run simultaneously:

1. The first instance creates its lock file successfully and proceeds with the operation
2. Subsequent instances fail to create the lock file (due to exclusive creation) and enter a retry loop
3. The retry mechanism waits 1 second between attempts and logs a warning message
4. Once the first instance completes and releases its lock, the next waiting instance can acquire the lock and proceed

**Example retry behavior:**
```console
$ tenv tofu install 1.6.0 & tenv tofu install 1.6.1
[1] Installing OpenTofu 1.6.0
[2] can not write .lock file, will retry: file already exists
[2] can not write .lock file, will retry: file already exists
[1] Installation of OpenTofu 1.6.0 successful
[2] Installing OpenTofu 1.6.1
[2] Installation of OpenTofu 1.6.1 successful
```

**Lock scope:**
- **Operations that modify versions** (`install`, `uninstall`) use locks to prevent conflicts
- **Read-only operations** (`list`, `list-remote`, `detect`) don't need locks
- **Batch operations** (`InstallMultiple` API) use a single lock for the entire batch
- Locks are automatically cleaned up when operations finish (success or failure)
- Interrupt signals (Ctrl+C) and `SIGTERM` properly release locks to prevent deadlocks

### Signature support {/* #signature-support */}

#### OpenTofu signature support

**tenv** checks the sha256 checksum and the signature of the checksum file with [cosign](https://github.com/sigstore/cosign) (if present on your machine) or PGP (via [gopenpgp](https://github.com/ProtonMail/gopenpgp)). However, unstable OpenTofu versions are signed only with cosign (in this case, if cosign is not found, **tenv** displays a warning).

#### Terraform signature support

**tenv** checks the sha256 checksum and the PGP signature of the checksum file (via [gopenpgp](https://github.com/ProtonMail/gopenpgp), there is no cosign signature available).

#### Terragrunt signature support

**tenv** checks the sha256 checksum (there is no signature available).

#### Atmos signature support

**tenv** checks the sha256 checksum (there is no signature available).
