---
id: troubleshooting
title: Troubleshooting
sidebar_label: Troubleshooting
---

# Troubleshooting

## Common Issues

### tenv not found in PATH

If `tenv` is not found in your PATH, make sure the directory containing the `tenv` binary is in your PATH.

You can use `tenv update-path` to display the updated PATH:

```console
export PATH=$(tenv update-path)
```

### Version not installed

If tenv cannot find a version, try installing it first:

```console
tenv <tool> install
```

Or enable auto-install:

```console
TENV_AUTO_INSTALL=true tenv <tool> use latest
```

### Rate limiting from GitHub API

If you encounter GitHub API rate limits, set a GitHub token:

```console
export TENV_GITHUB_TOKEN=your_token_here
```

Or use a GitHub App:

```console
export TENV_GITHUB_APP_ID=your_app_id
export TENV_GITHUB_APP_PEM_FILE=/path/to/private-key.pem
```

### Cosign verification failures

If cosign verification fails, make sure cosign is installed:

```console
cosign version
```

Or disable signature verification:

```console
export TENV_VALIDATION=sha
```

Or skip validation entirely (not recommended):

```console
export TENV_VALIDATION=none
```

### Permission issues

If you encounter permission issues, try running as the appropriate user or check file permissions in `TENV_ROOT`.