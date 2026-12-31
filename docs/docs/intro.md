---
id: intro
title: Introduction
sidebar_label: Introduction
---

# About tenv

**tenv** is a version manager for OpenTofu, Terraform, Terragrunt, Terramate and Atmos, written in Go.

It simplifies the complexity of handling different versions of these tools, ensuring developers and DevOps professionals can focus on building and deploying efficiently.

## Key Features

- **Versatile version management**: Easily switch between different versions of OpenTofu, Terraform, Terragrunt, Terramate and Atmos
- **Semver 2.0.0 Compatibility**: Uses go-version for semantic versioning and HCL parser to extract required version constraints
- **Signature verification**: Supports cosign and PGP
- **Intuitive installation**: Simple installation with Homebrew, MacPorts, Chocolatey, Scoop, and manual options
- **Go module**: Callable as Go module with Semver compatibility promise

## Difference with asdf

- **tenv** is more specific and has features dedicated to OpenTofu, Terraform, Terragrunt, Terramate and Atmos
- **tenv** is distributed as independent binaries and does not rely on any shell or other CLI executable
- **tenv** performs better in terms of performance and platform compatibility

## Table of Contents

<details markdown="1">
  <summary>Table of Contents</summary>
  <ol>
    <li><a href="#about-the-project">About The Project</a></li>
    <li><a href="#key-features">Key Features</a></li>
    <li><a href="#difference-with-asdf">Difference with asdf</a></li>
    <li><a href="#getting-started">Getting Started</a></li>
    <li><a href="#usage">Usage</a></li>
    <li><a href="#environment-variables">Environment variables</a></li>
    <li><a href="#version-files">Version files</a></li>
    <li><a href="#troubleshooting">Troubleshooting</a></li>
    <li><a href="#technical-details">Technical details</a></li>
    <li><a href="#verifying-signature">Verifying tenv Signatures</a></li>
    <li><a href="#contributing">Contributing</a></li>
    <li><a href="#community">Community</a></li>
    <li><a href="#authors">Authors</a></li>
    <li><a href="#licence">Licence</a></li>
  </ol>
</details>