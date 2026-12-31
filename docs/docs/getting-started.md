---
id: getting-started
title: Getting Started
sidebar_label: Getting Started
---

### Prerequisites {/* #prerequisites */}
If you need to enable cosign checks, install the `cosign` tool (v2.0+) with one of the following commands:

#### macOS (Homebrew, MacPorts)

Installation via Homebrew:
```sh
brew install cosign
```

Installation via MacPorts:
```sh
sudo port install cosign
```

#### Windows (go install)

```sh
go install github.com/sigstore/cosign/v2/cmd/cosign@latest
```

#### Alpine Linux

```sh
apk add cosign
```

#### Arch Linux

```sh
sudo pacman -S cosign
```

#### Gentoo (Portage)

```sh
emerge --ask app-containers/cosign
```

#### Linux: RPM

```sh
LATEST_VERSION=$(curl https://api.github.com/repos/sigstore/cosign/releases/latest | jq -r .tag_name | tr -d "v")
curl -O -L "https://github.com/sigstore/cosign/releases/latest/download/cosign-${LATEST_VERSION}-1.x86_64.rpm"
sudo rpm -ivh cosign-${LATEST_VERSION}-1.x86_64.rpm
```

#### Linux: dpkg

```sh
LATEST_VERSION=$(curl https://api.github.com/repos/sigstore/cosign/releases/latest | jq -r .tag_name | tr -d "v")
curl -O -L "https://github.com/sigstore/cosign/releases/latest/download/cosign_${LATEST_VERSION}_amd64.deb"
sudo dpkg -i cosign_${LATEST_VERSION}_amd64.deb
```

### Installation {/* #installation */}

#### Automatic Installation {/* #automatic-installation */}
##### Arch Linux (AUR, Nix)

This package is available in the Arch User Repository.
It can be installed using the yay AUR helper:
```sh
yay tenv-bin
```

Installation via Nix package manager:
```sh
nix-env -i tenv
```

##### macOS (Homebrew, MacPorts, Nix)

Installation via Homebrew:
```console
brew install tenv
```

Installation via MacPorts:
```console
sudo port install tenv
```

Installation via Nix package manager:
```console
nix-env -i tenv
```

##### Windows (Chocolatey, Scoop etc.)

Installation via Chocolatey:
```console
choco install tenv
```

Installation via Scoop:
```console
scoop install tenv
```

Installation via Nix package manager:
```console
nix-env -i tenv
```

Installation via WinGet package manager:
```console
winget install Tofuutils.Tenv
```

##### Linux: Snapcraft

```sh
snap install tenv
```

##### Alpine

```sh
apk add tenv --repository=http://dl-cdn.alpinelinux.org/alpine/edge/testing/
```

###### Installation via Cloudsmith Artifact Management Platform

Setup Cloudsmith repository [automatically](https://help.cloudsmith.io/docs/alpine-repository#public-repositories):
```sh
sudo apk add --no-cache bash
curl -1sLf 'https://dl.cloudsmith.io/public/tofuutils/tenv/cfg/setup/bash.alpine.sh' | sudo bash
```
Install via apk:
```sh
apk add tenv
```

##### Ubuntu

###### Install via PPA
Add the [Launchpad PPA](https://launchpad.net/~kvendingoldo/+archive/ubuntu/tenv) (amd64, arm64, armhf):
```sh
sudo add-apt-repository ppa:kvendingoldo/tenv
sudo apt update
sudo apt install tenv
```

###### Install via dpkg

```sh
LATEST_VERSION=$(curl --silent https://api.github.com/repos/tofuutils/tenv/releases/latest | jq -r .tag_name)
curl -O -L "https://github.com/tofuutils/tenv/releases/latest/download/tenv_${LATEST_VERSION}_amd64.deb"
sudo dpkg -i "tenv_${LATEST_VERSION}_amd64.deb"
```

###### Install via Nix
Installation via Nix package manager:
```console
nix-env -i tenv
```

###### Installation via Cloudsmith Artifact Management Platform
Setup Cloudsmith repository [automatically](https://help.cloudsmith.io/docs/debian-repository#public-repositories):
```sh
curl -1sLf 'https://dl.cloudsmith.io/public/tofuutils/tenv/cfg/setup/bash.deb.sh' | sudo bash
```
Install via apt:
```sh
sudo apt install tenv
```

##### Red Hat

###### Installation via Cloudsmith Artifact Management Platform
Setup Cloudsmith repository [automatically](https://help.cloudsmith.io/docs/redhat-repository#public-repositories):
```sh
curl -1sLf 'https://dl.cloudsmith.io/public/tofuutils/tenv/cfg/setup/bash.rpm.sh' | sudo bash
```
Install via yum:
```sh
sudo yum install tenv
```

##### NixOS

###### nix-env

```sh
nix-env -iA nixos.tenv
```

###### NixOS Configuration
Add the following Nix code to your NixOS Configuration, usually located in /etc/nixos/configuration.nix
```console
environment.systemPackages = [
    pkgs.tenv
  ];
```
###### nix-shell

```sh
nix-shell -p tenv
```

##### Gentoo (Portage)

tenv is not yet packaged in the official Gentoo repository or in the [GURU](https://gitlab.com/gentoo-ci/guru) community overlay, so install the binaries from the release archive:

```sh
TENV_VERSION=$(curl --silent https://api.github.com/repos/tofuutils/tenv/releases/latest | jq -r .tag_name)
curl -O -L "https://github.com/tofuutils/tenv/releases/latest/download/tenv_${TENV_VERSION}_Linux_x86_64.tar.gz"
tar -xzf "tenv_${TENV_VERSION}_Linux_x86_64.tar.gz"
sudo install -m 0755 tenv tf tofu terraform terragrunt terramate atmos -t /usr/local/bin
```

On Gentoo, Portage manages a single system version of Terraform (`app-admin/terraform`): **tenv** complements it by managing multiple OpenTofu, Terraform, Terragrunt, Terramate and Atmos versions per project in the `TENV_ROOT` directory (`~/.tenv` by default).

#### Manual Installation {/* #manual-installation */}
Get the most recent packaged binaries (`.deb`, `.rpm`, `.apk`, `pkg.tar.zst`, `.zip` or `.tar.gz` format) by visiting the [release page](https://github.com/tofuutils/tenv/releases). After downloading, unzip the folder and seamlessly integrate it into your system's `PATH`.


#### Docker Installation {/* #docker-installation */}

You can use dockerized version of tenv via the following command:

```sh
docker run -it --rm tofuutils/tenv:latest help
```
The Docker container is not meant for running tenv in CI pipelines. For local use, you should use one of the [packaged binaries](#manual-installation).

### Install shell completion {/* #shell-completion */}

> [!NOTE]
> If you install tenv via Brew, MacPorts, or Nix, completion will be installed automatically.

#### zsh

```console
tenv completion zsh > ~/.tenv.completion.zsh
echo "source \$HOME/.tenv.completion.zsh" >> ~/.zshrc
```

#### Oh My Zsh

```console
tenv completion zsh > ~/.oh-my-zsh/completions/_tenv
```

Make sure the completions folder `~/.oh-my-zsh/completions` is listed under `$fpath`:

```console
print -l $fpath
```

#### PowerShell

```console
tenv completion powershell | Out-String | Invoke-Expression
```

#### bash

```console
tenv completion bash > ~/.tenv.completion.bash
echo "source \$HOME/.tenv.completion.bash" >> ~/.bashrc
```

#### fish

```console
tenv completion fish > ~/.tenv.completion.fish
echo "source \$HOME/.tenv.completion.fish" >> ~/.config/fish/config.fish
```
