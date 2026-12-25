<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/banner.svg">
  <source media="(prefers-color-scheme: light)" srcset=".github/banner-light.svg">
  <img alt="actup — GitHub Actions version updates, with release tags rising from v4 to v5." src=".github/banner-light.svg">
</picture>

`actup` checks the GitHub Actions used in a repository and updates their version references.

## Installation

Download the release for your platform from [releases](https://github.com/coalaura/actup/releases), extract the executable and place it on your `PATH`.

## Usage

Run `actup` from the root of a repository:

```sh
actup
```

By default, `actup` reports available major-version updates without changing any files.

```sh
# Apply major-version updates.
actup --apply

# Report minor and patch updates as well.
actup --full

# Apply all available updates.
actup --full --apply

# Pin actions to the latest release commit and refresh tracked pins.
actup --pin --apply

# Also update untracked commit hashes and add version comments.
actup --pin --force --apply

# Check a single workflow file instead of .github/workflows.
actup --file .github/workflows/release.yml
```

Use `actup --help` to view all command options.

## Behavior

- Workflow files are read from `.github/workflows` or from the single file given with `--file`.
- Both `.yml` and `.yaml` files are supported.
- Every file read and action found is listed; actions with an update are highlighted.
- Versions are resolved from each action's latest GitHub release.
- The default mode updates references to major tags such as `v4`.
- `--full` uses the complete release version, such as `v4.2.1`.
- `--pin` writes the full commit SHA and release tag, for example `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`. Run `--pin` again to update these pins, including minor and patch releases.
- `--pin` leaves existing commit hashes alone unless their comment starts with a version. Use `--pin --force` to move untracked full hashes to the latest release and add the version comment, even when the hash is already current.
- Without `--pin`, commit hashes are left unchanged. Local actions and branches are always skipped.
- Files are written only when `--apply` is provided.
