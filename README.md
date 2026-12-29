# tfenvgo

Terraform version manager like [tfenv](https://github.com/tfutils/tfenv) but written in Go. Now supports Opentofu!

> **WARNING:** This is my first project written in Go to learn it. It is inspired by `tfenv`, but is written without inspecting the source, only documentation is used.

## OpenTofu support

`tfenvgo` manages both **Terraform** and **OpenTofu** (`tofu`) side-by-side. Use the `--flavor` flag or the `flavor` command to switch between them.

## Why use `tfenvgo` instead of `tfenv`?

Here are the reasons:

1. Distributed as a single binary, easy to install.
2. `min-required` and `latest-allowed` don't have limitations as `tfenv`: `tfenvgo` uses real Go regex.
3. Ability to work with *pre-release* Terraform versions (see `--include-prerelease` flag).
4. `tfenvgo` is faster by around 50%.
5. Supports opentofu out of the box

## Support

Currently, `tfenvgo` supports the following OS and archs:

* Linux
  * AMD64
  * ARM64
* macOS
  * AMD64
  * ARM64
* Windows - *Not supported and will not be*

### Quickstart

```sh
# Set OpenTofu as the persistent default
tfenvgo flavor tofu

# Install and activate the latest OpenTofu release
tfenvgo install latest
tfenvgo use latest

# Now ~/.tfenvgo/bin/tofu points to the installed binary
tofu version

# Override flavor for a single command without changing the default
tfenvgo install latest --flavor terraform
tfenvgo list --flavor terraform
```

Both flavors are fully isolated — installed versions live under separate directories and have independent active-version symlinks:

```text
~/.tfenvgo/
├── flavor                          # persisted default: "tofu" or "terraform"
├── bin/
│   ├── terraform -> ../versions/terraform/1.5.7/terraform
│   └── tofu      -> ../versions/tofu/1.8.0/tofu
└── versions/
    ├── terraform/1.5.7/terraform
    └── tofu/1.8.0/tofu
```

### Flavor resolution order

1. `--flavor <value>` flag (highest priority)
2. `TFENVGO_FLAVOR` environment variable
3. `~/.tfenvgo/flavor` file (written by `tfenvgo flavor <value>`)
4. `terraform` (built-in default)

### tfenvgo flavor [tofu|terraform]

Get or set the default binary flavor.

```sh
# Print the currently resolved flavor and where it comes from
tfenvgo flavor

# Persist "tofu" as the default for all future invocations
tfenvgo flavor tofu

# Switch back to terraform
tfenvgo flavor terraform
```

## Installation

### Homebrew

```sh
brew tap dmakeienko/tap
brew install tfenvgo
```

To upgrade to the latest version:

```sh
brew upgrade tfenvgo
```

### Manual

1. Get the latest release: 

  ```sh
  ARCH=$(uname -m); ARCH=${ARCH/x86_64/amd64}; curl -sSL "https://github.com/dmakeienko/tfenvgo/releases/download/$(curl -s "https://api.github.com/repos/dmakeienko/tfenvgo/releases" | jq -r '.[].tag_name' | head -1)/tfenvgo-$(curl -s "https://api.github.com/repos/dmakeienko/tfenvgo/releases" | jq -r '.[].tag_name' | head -1)-$(uname -s)-$ARCH.tar.gz" | tar xzf -
  ```

OR

1.1 Download specific version:

  ```sh
  VERSION="vX.Y.Z"
  PLATFORM=$(uname -s)
  ARCH=$(uname -m); ARCH=${ARCH/x86_64/amd64}

  curl -LO https://github.com/dmakeienko/tfenvgo/releases/download/$VERSION/tfenvgo-$VERSION-$PLATFORM-$ARCH.tar.gz
  ```

1.2 Then unarchive it:

  ```sh
  tar -xvzf tfenvgo-$VERSION-$PLATFORM-$ARCH.tar.gz
  ```


2. Install `tfenvgo` into any location that is in your `PATH`:

  ```sh
  sudo mv tfenvgo /usr/local/bin
  ```

3. Update your shell profile:

  Add the following line to your shell config file:

  ```sh
  export PATH=$PATH:$HOME/.tfenvgo/bin
  ```

  Optionally, run:

  ```sh
  tfenvgo init
  ```

  This command will precreate the `$HOME/.tfenvgo/bin` folder structure.

## Usage

### tfenvgo install [version]

Install a specific version of Terraform. If no parameter is passed, the version to install is resolved automatically via the **TFENVGO_TERRAFORM_VERSION** environment variable or **.terraform-version** file, in that order of precedence. If no argument is provided, it will default to the `latest`.

**Available options:**

* `x.y.z` - Semver 2.0.0 string specifying the exact version to install.
* `latest` - Syntax to install the latest available *stable* version.
* `latest-allowed` - Syntax to scan your Terraform files to detect which version is maximally allowed.
* `min-required` - Syntax to scan your Terraform files to detect which version is minimally required.
* `latest "regex"` - Syntax to install the latest version matching the regex.

> NOTE: because some symbols interpreted by shell as commands, use quotes (" or ') to specify regex.
> NOTE: `latest "regex"` is a [Go regular expression](https://pkg.go.dev/regexp/syntax) matched against version numbers, for example `'^1\.5\.'`. It only considers stable versions unless `--include-prerelease` is set.

**Available flags:**

* `--include-prerelease` - Include prerelease versions when specifying `latest`, e.g., *1.12.0-alpha20250213*, *0.12.0-rc1*, etc.
* `--skip-verify` - Install without [verifying the download](#download-verification).

**Environment variables:**

* `TFENVGO_ARCH` - Specify to install the binary for a different architecture than your own.
* `TFENVGO_OS_TYPE` - Specify to install the binary for a different OS type than your own.
* `TFENVGO_DOWNLOAD_TIMEOUT` - Timeout for downloading the binary. Defaults to `300` seconds.
* `TFENVGO_SKIP_VERIFY` - Set to `true` to install without [verifying the download](#download-verification).

### tfenvgo use [version]

Switch to a specific version to use. If no parameter is passed, the version to use is resolved automatically via the **TFENVGO_TERRAFORM_VERSION** environment variable or **.terraform-version** file, in that order of precedence, defaulting to `latest` if none are found.

**Available options:**

* `x.y.z` - Semver 2.0.0 string specifying the exact version to use.
* `latest` - Syntax to use the latest installed *stable* version.
* `min-required` - Syntax to scan your Terraform files to detect which version is minimally required.
* `latest-allowed` - Syntax to scan your Terraform files to detect which version is the latest allowed.
* `latest "regex"` - Syntax to install the latest version matching the regex.

> NOTE: because some symbols interpreted by shell as commands, use quotes (" or ') to specify regex.
> NOTE: `latest "regex"` is a [Go regular expression](https://pkg.go.dev/regexp/syntax) matched against version numbers, for example `'^1\.5\.'`. It only considers stable versions unless `--include-prerelease` is set.

**Available flags:**

* `--include-prerelease` - Include prerelease versions when specifying `latest`.
* `--skip-verify` - If the version has to be installed first, do it without [verifying the download](#download-verification).

## Download verification

Before unpacking a download, `tfenvgo` checks that:

1. the release's `SHA256SUMS` file is signed by the publisher, using the PGP public key built into `tfenvgo`;
2. the archive has the SHA256 listed in that file.

If either check fails, nothing is installed and the active version does not change. The keys are:

| Flavor | Key fingerprint |
|--------|-----------------|
| Terraform ([public key](https://www.hashicorp.com/.well-known/pgp-key.txt)) | `C874 011F 0AB4 0511 0D02 1055 3436 5D94 72D7 468F` |
| OpenTofu ([public key](https://get.opentofu.org/opentofu.asc)) | `E3E6 E43D 84CB 852E ADB0 051D 0C0A F313 E5FD 9F80` |

Some OpenTofu pre-releases, such as `1.6.0-rc1`, have no PGP signature, so they can only be installed without verification.

To turn verification off, pass `--skip-verify` to `install` or `use`, or set `TFENVGO_SKIP_VERIFY=true`. The flag wins over the variable, so `--skip-verify=false` verifies even when the variable is set.

> **NOTE:** Only new downloads are verified. Versions that are already installed are not checked again.

### tfenvgo uninstall [version]

Uninstall a specific version of Terraform.

**Available options:**

* `x.y.z` - Semver 2.0.0 string specifying the exact version to uninstall.
* `latest` - Syntax to uninstall the latest present version.
* `latest "regex"` - Syntax to install the latest version matching the regex.

> NOTE: because some symbols interpreted by shell as commands, use quotes (" or ') to specify regex.
> NOTE: `latest "regex"` is a [Go regular expression](https://pkg.go.dev/regexp/syntax) matched against version numbers, for example `'^1\.5\.'`. It only considers stable versions unless `--include-prerelease` is set.

**Available flags:**

* `--include-prerelease` - Include prerelease versions when specifying `latest`, e.g., *1.12.0-alpha20250213*, *0.12.0-rc1*, etc.

### tfenvgo list

List all available Terraform versions installed locally. By default, it fetches *only stable* versions.

**Available flags:**

* `--include-prerelease` - Include prerelease versions, e.g., *1.12.0-alpha20250213*, *0.12.0-rc1*, etc.

### tfenvgo list-remote

Get all available versions of Terraform from the Hashicorp release page. By default, it fetches *only stable* versions.

**Available flags:**

* `--include-prerelease` - Include prerelease versions, e.g., *1.12.0-alpha20250213*, *0.12.0-rc1*, etc.

### tfenvgo pin

Write the current Terraform version set by `tfenvgo` to the `.terraform-version` file.

### tfenvgo version (version-name)

Display the current Terraform version set by `tfenvgo`.

## Environment variables

* `TFENVGO_ARCH` - Specifies the architecture. The default architecture is defined during compilation. Override to download the Terraform binary for another architecture.
* `TFENVGO_OS_TYPE` - Specifies the OS type. The default OS type is defined during compilation. Override to download the Terraform binary for another OS.
* `TFENVGO_TERRAFORM_VERSION` - If not an empty string, this variable overrides the Terraform version provided by the `.terraform-version` file and commands `tfenvgo install`, `tfenvgo use`.
* `TFENVGO_DOWNLOAD_TIMEOUT` - Timeout for downloading a binary, applied to both the HTTP client and the request context. Accepts a plain number of seconds (`600`) or a Go duration string (`10m`, `90s`). Defaults to `300` seconds. Raise it for large binaries or slow/unstable connections.

* `TFENVGO_SKIP_VERIFY` - Set to `true` to skip [download verification](#download-verification). Accepts `true`, `false`, `1` or `0`.

## .terraform-version file

If you put a `.terraform-version` file in your project root, `tfenvgo` detects it and uses the version written in it. The first line that is not blank or a comment (`#`) must be one of:

* `x.y.z`, optionally with a `v` prefix or a pre-release suffix such as `1.12.0-rc1`
* `latest`
* `latest:<regex>`, for example `latest:^1\.5\.`
* `latest-allowed`
* `min-required`

Anything else is an error: `tfenvgo` does not fall back to the latest version.

> **NOTE:** The `TFENVGO_TERRAFORM_VERSION` environment variable can be used to override the version specified by the `.terraform-version` file.

For `tfenvgo` to be able to detect the `.terraform-version` file, add the provided shell hook to your shell config (`.zshrc` or `.bashrc`):

```sh
cd() {
  builtin cd "$@" || return

  if [ -f ".terraform-version" ]; then
    tfenvgo use
  fi
}
```

## Version constraints

`latest-allowed` and `min-required` read `required_version` from the `.tf` files in the current directory. It is evaluated with [hashicorp/go-version](https://github.com/hashicorp/go-version), the library Terraform uses, and only stable versions are considered.

| Constraint | Matches |
|------------|---------|
| `1.5.7` or `= 1.5.7` | exactly 1.5.7 |
| `!= 1.5.7` | any version except 1.5.7 |
| `>`, `>=`, `<`, `<=` | versions compared with the given one |
| `~> 1.5` | `>= 1.5, < 2.0` |
| `~> 1.5.0` | `>= 1.5.0, < 1.6.0` |
| `>= 1.5, < 1.9` | all comma-separated conditions |

See Terraform's [version constraint syntax](https://developer.hashicorp.com/terraform/language/expressions/version-constraints) for details.
