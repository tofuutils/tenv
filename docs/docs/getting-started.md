---
id: getting-started
title: Getting Started
sidebar_label: Getting Started
---

# Getting Started

## Prerequisites

If you need to enable cosign checks, install `cosign` (v.2.0+) tool.

### MacOS (Homebrew, MacPorts)

```sh
brew install cosign
```

### Windows (go install)

```sh
go install github.com/sigstore/cosign/v2/cmd/cosign@latest
```

### Alpine Linux

```sh
apk add cosign
```

### Arch Linux

```sh
sudo pacman -S cosign
```

### Gentoo (Portage)

```sh
emerge --ask app-containers/cosign
```

### Linux: RPM

```sh
LATEST_VERSION=$(curl https://api.github.com/repos/sigstore/cosign/releases/latest | jq -r .tag_name | tr -d "v")
curl -O -L "https://github.com/sigstore/cosign/releases/latest/download/cosign-${LATEST_VERSION}-1.x86_64.rpm"
sudo rpm -ivh cosign-${LATEST_VERSION}-1.x86_64.rpm
```

### Linux: dkpg

```sh
LATEST_VERSION=$(curl https://api.github.com/repos/sigstore/cosign/releases/latest | jq -r .tag_name | tr -d "v")
curl -O -L "https://github.com/sigstore/cosign/releases/latest/download/cosign_${LATEST_VERSION}_amd64.deb"
sudo dpkg -i cosign_${LATEST_VERSION}_amd64.deb
```

## Installation

### Automatic Installation

#### Arch Linux (AUR, Nix)

```sh
yay tenv-bin
nix-env -i tenv
```

#### MacOS (Homebrew, MacPorts, Nix)

```console
brew install tenv
sudo port install tenv
nix-env -i tenv
```

#### Windows (Chocolatey, Scoop etc.)

```console
choco install tenv
scoop install tenv
nix-env -i tenv
winget install Tofuutils.Tenv
```

#### Linux: Snapcraft

```sh
snap install tenv
```

#### Alpine

```sh
apk add tenv --repository=http://dl-cdn.alpinelinux.org/alpine/edge/testing/
```

#### Ubuntu

```sh
sudo add-apt-repository ppa:kvendingoldo/tenv
sudo apt update
sudo apt install tenv
```

#### RedHat

```sh
curl -1sLf 'https://dl.cloudsmith.io/public/tofuutils/tenv/cfg/setup/bash.rpm.sh' | sudo bash
sudo yum install tenv
```

#### NixOS

```sh
nix-env -iA nixos.tenv
```

#### Gentoo (Portage)

Install the binaries from the release archive:

```sh
TENV_VERSION=$(curl --silent https://api.github.com/repos/tofuutils/tenv/releases/latest | jq -r .tag_name)
curl -O -L "https://github.com/tofuutils/tenv/releases/latest/download/tenv_${TENV_VERSION}_Linux_x86_64.tar.gz"
tar -xzf "tenv_${TENV_VERSION}_Linux_x86_64.tar.gz"
sudo install -m 0755 tenv tf tofu terraform terragrunt terramate atmos -t /usr/local/bin
```

### Manual Installation

Get the most recent packaged binaries by visiting the [release page](https://github.com/tofuutils/tenv/releases).

### Docker Installation

```sh
docker run -it --rm tofuutils/tenv:latest help
```

### Shell Completion

#### zsh

```console
tenv completion zsh > ~/.tenv.completion.zsh
echo "source \$HOME/.tenv.completion.zsh" >> ~/.zshrc
```

#### Oh My Zsh

```console
tenv completion zsh > ~/.oh-my-zsh/completions/_tenv
```

#### powershell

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