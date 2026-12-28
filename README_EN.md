# release-changelog-action

[![GitHub Visits](https://visitor-badge.laobi.icu/badge?page_id=github/dtapps/release-changelog-action)](https://github.com/dtapps/release-changelog-action) [![GitHub Latest Release](https://img.shields.io/github/v/release/dtapps/release-changelog-action?style=flat)](https://github.com/dtapps/release-changelog-action/releases) [![GitHub Time Since Last Release](https://img.shields.io/github/release-date/dtapps/release-changelog-action)](https://github.com/dtapps/release-changelog-action) [![GHCR Pulls](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fghcr-badge.elias.eu.org%2Fapi%2Fdtapps%2Frelease-changelog-action%2Frelease-changelog-action&query=downloadCount&label=ghcr%20pulls&logo=docker&logoColor=white&color=2496ed)](https://github.com/dtapps/release-changelog-action/pkgs/container/release-changelog-action) [![GitHub Release Downloads](https://img.shields.io/github/downloads/dtapps/release-changelog-action/total?logo=github&color=blue)](https://github.com/dtapps/release-changelog-action/releases) [![GitHub Repository Age](https://img.shields.io/github/created-at/dtapps/release-changelog-action)](https://github.com/dtapps/release-changelog-action) [![Go version](https://img.shields.io/github/go-mod/go-version/dtapps/release-changelog-action?style=flat)](https://go.dev/) [![License](https://img.shields.io/github/license/dtapps/release-changelog-action?style=flat)](LICENSE)

Generate changelog content from Git tags and commit history in GitHub Actions, and produce body text ready to use for a GitHub Release, Issue, or Discussions.

- `changelog`: Generate Markdown changelog content.
- `release`: Generate a full Release body, including version, commits, build time, download attachments, and verification instructions.
- `issue`: Generate an Issue body: release information first (version, release type, commits, build time), followed by the full changelog, without download or verification sections.
- `discussions`: Identical to `issue`, used to generate a GitHub Discussions body.
- Automatically infer the repository URL, download URL, commit links, and current commit SHA.
- Does not create, delete, or move Releases / Git tags.
- No build required: the composite Action downloads the static binary for the runner platform (linux / darwin / windows) from the matching Release archive.

## Quick start

### Generate changelog content

```yaml
name: Generate changelog

on:
  push:
    tags:
      - 'v*'

permissions:
  contents: read

jobs:
  changelog:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Generate changelog content
        id: changelog
        uses: dtapps/release-changelog-action@main
        with:
          mode: changelog
          version: ${{ github.ref_name }}
          fetch_tags: false

      - name: Show the output file
        env:
          BODY_FILE: ${{ steps.changelog.outputs.body_file }}
        run: cat "$BODY_FILE"
```

### Generate a Release body

Place the archives or installers to be released in `dist/` first, then run the Action.

```yaml
name: Generate release body

on:
  push:
    tags:
      - 'v*'

permissions:
  contents: read

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Prepare release artifacts
        run: |
          mkdir -p dist
          printf 'artifact\n' > dist/App-linux-amd64.tar.gz

      - name: Generate Release body
        id: release
        uses: dtapps/release-changelog-action@main
        with:
          mode: release
          version: ${{ github.ref_name }}
          artifact_dir: dist
          fetch_tags: false

      - name: Upload the body as an artifact
        uses: actions/upload-artifact@v4
        with:
          name: release-body
          path: ${{ steps.release.outputs.body_file }}
```

In production, replace `@main` with a verified version tag or commit SHA.

### Generate an Issue body

The release information is emitted first, followed by the full changelog. The result can be used directly as a GitHub Issue body.

```yaml
- name: Generate Issue body
  id: issue
  uses: dtapps/release-changelog-action@main
  with:
    mode: issue
    version: ${{ github.ref_name }}
    fetch_tags: false
```

The `discussions` mode is identical to `issue`; simply change `mode` to `discussions`.

## Inputs

GitHub Actions converts `with` parameters into `INPUT_*` environment variables. Boolean values use `true` / `false`.

| Parameter                 | Type    | Default                                     | Description                                                                                                                                                                                            |
|---------------------------|---------|---------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `mode`                    | string  | None, required                              | Output mode: `changelog` (changelog content only) / `release` (full Release body) / `issue` (release information + changelog) / `discussions` (same as `issue`)                                        |
| `version`                 | string  | None, required                              | Current version, accepting `vX.Y.Z`, `vX.Y.Z-rc.N`, `vX.Y.Z-beta.N`, `vX.Y.Z-alpha.N`, `vX.Y.Z-nightly.YYYYMMDD`, `vYYYYMMDDHHmmss`; a missing `v` prefix is added automatically                       |
| `cli_version`             | string  | `latest`                                    | CLI version to run, a Release tag such as `v1.2.3`; `latest` means the latest stable release                                                                                                           |
| `config_file`             | string  | `.github/release-changelog.{yml,yaml}`      | Config file path, relative to `workspace`, only `.yml` / `.yaml` are supported; when unset, `.yml` then `.yaml` are tried and all-missing is skipped silently; an explicitly specified path must exist |
| `workspace`               | string  | `GITHUB_WORKSPACE`                          | Git repository directory; defaults to `.` when GitHub environment variables are not set                                                                                                                |
| `out_file`                | string  | `release_body.md`                           | Body output file; relative paths are based on `workspace`                                                                                                                                              |
| `repo_url`                | string  | `GITHUB_SERVER_URL/GITHUB_REPOSITORY`       | Repository page URL                                                                                                                                                                                    |
| `download_base`           | string  | `{repo_url}/releases/download/{version}`    | Download URL prefix for artifacts                                                                                                                                                                      |
| `stable_url`              | string  | `{repo_url}/releases`                       | Latest stable release page URL                                                                                                                                                                         |
| `commit_url`              | string  | `{repo_url}/commit`                         | Commit detail page URL prefix                                                                                                                                                                          |
| `commit`                  | string  | `GITHUB_SHA`                                | Release commit; only accepts a 40-character lowercase hexadecimal SHA                                                                                                                                  |
| `build_time`              | string  | Current local time zone; UTC if unavailable | Build time; accepts RFC3339, `YYYY-MM-DD HH:mm:ss`, `YYYY-MM-DD`; the body always outputs `YYYY-MM-DD HH:mm:ss ±HH:MM (time zone name)`                                                                |
| `artifact_dir`            | string  | `dist`                                      | Release artifact directory; relative paths are based on `workspace`                                                                                                                                    |
| `artifact_layout`         | string  | `single`                                    | Artifact table layout: `single` (single component) / `triplet` (multiple components; the first segment of the filename is used as the component name)                                                  |
| `artifact_exclude`        | string  | `SHA256SUMS,BUILD_TIME,GIT_COMMIT`          | Exact file names to omit from the download table; separate multiple values with commas. Used when unset or empty                                                                                       |
| `artifact_exclude_prefix` | string  | `updater-`                                  | File name prefixes to omit from the download table; a file is excluded when its name starts with any value. Used when unset or empty                                                                   |
| `download_icons`          | string  | `""`                                        | Icon columns enabled in the download table; separate multiple values with commas. Supports `downloads` (live download counts) and `virustotal`; unset or empty renders no icon column                  |
| `changelog_limit`         | integer | `50`                                        | Maximum number of entries shown per commit group; `0` hides individual entries                                                                                                                         |
| `first_release`           | string  | Built-in "First release" text               | Body text for the first release (when no earlier baseline tag exists); supports multiline text; leave empty to use the built-in text                                                                   |
| `fetch_tags`              | boolean | `true`                                      | Whether to best-effort run `git fetch --tags --quiet --force`                                                                                                                                          |
| `fetch_history`           | boolean | `true`                                      | Whether to best-effort complete Git history for shallow clones                                                                                                                                         |

When `repo_url` is not set explicitly, the Action derives it from `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY`, so it works with both GitHub.com and GitHub Enterprise.

When rendering a Release body offline, you may omit `repo_url`, but must provide both `download_base` and `commit_url`. The `issue` / `discussions` modes, like `changelog`, do not require release artifacts and can run offline; when `repo_url` is provided, commit links and the stable release URL are derived automatically.

## Configuration file

In addition to `with` parameters, the Action supports a YAML config file (only `.yml` / `.yaml`). When `config_file` is unset, it tries `.github/release-changelog.yml` then `.github/release-changelog.yaml` and skips when neither exists; `config_file` can point to another path.

- Top-level keys are global configuration and apply to all modes; `changelog` / `release` / `issue` / `discussions` are mode-specific sections that apply only in the corresponding mode.
- Priority: `with` parameters > mode-specific config > global config > built-in defaults.
- Configurable keys match the input table: `out_file`, `repo_url`, `download_base`, `stable_url`, `commit_url`, `commit`, `build_time`, `artifact_dir`, `artifact_layout`, `artifact_exclude`, `artifact_exclude_prefix`, `download_icons`, `changelog_limit`, `first_release`, `fetch_tags`, `fetch_history`; `mode`, `version`, `workspace`, and `config_file` can only be passed via `with`.
- Unknown keys cause parsing to fail; see the complete example in `release-changelog.example.yml` at the repository root, plus `release-changelog.changelog.example.yml`, `release-changelog.release.example.yml`, and `release-changelog.issue.example.yml`.
- The config file is optional: when neither default extension exists, or the file is empty or comment-only, it is treated as "no config" and built-in defaults apply.

```yaml
# .github/release-changelog.yml
out_file: release_body.md      # Global configuration
changelog_limit: 50
fetch_tags: true
changelog:
  out_file: LATEST_CHANGELOG.md   # changelog mode override, higher priority than global
release:
  repo_url: https://github.com/dtapps/release-changelog-action
  artifact_dir: dist
  artifact_layout: single
issue:
  out_file: issue_body.md         # issue mode override, higher priority than global
discussions:
  out_file: discussion_body.md    # discussions mode override, same behavior as issue
```

The configuration file path actually used is printed on the `config_file=` line before execution starts; an empty value means no configuration file was read.

## Outputs

All modes print the parsed input parameters to standard error before execution starts to make CI-injected configuration easy to verify; standard output is reserved for the body.

Read outputs via `${{ steps.<step-id>.outputs.<output-name> }}`.

| Output           | Modes                               | Description                                                                                 |
|------------------|-------------------------------------|---------------------------------------------------------------------------------------------|
| `body_file`      | All                                 | Generated Markdown file path; inside the workspace it is relative to `GITHUB_WORKSPACE`     |
| `version`        | All                                 | End version of the changelog (current version)                                              |
| `previous_tag`   | All                                 | Start version of the changelog (selected baseline tag); empty for the first release         |
| `commit_count`   | All                                 | Number of commits between the previous tag and the current commit                           |
| `artifact_count` | All                                 | Number of artifacts detected in Release mode; `0` for `changelog` / `issue` / `discussions` |
| `build_time`     | `release` / `issue` / `discussions` | Build time with time zone, e.g. `2026-11-28 13:11:46 +08:00 (Asia/Shanghai)`                |
| `build_date`     | `release` / `issue` / `discussions` | Build date converted to the runtime time zone, formatted as `YYYY-MM-DD`                    |

The `Build time` line in the body and the `build_time` output use the same format: `YYYY-MM-DD HH:mm:ss ±HH:MM (time zone name)`, where `±HH:MM` is the offset from UTC; UTC is displayed as `+00:00 (UTC)`.

### `body_file` path

`body_file` returns a **relative path** inside the Runner workspace (using `/` separators). The default is `release_body.md`, meaning `release_body.md` at the repository root. If you set `out_file: dist/release_body.md`, `body_file` is `dist/release_body.md`.

Use it correctly: pass the step output directly to subsequent steps; do not manually prepend a path.

```yaml
- uses: softprops/action-gh-release@v2
  with:
    body_path: ${{ steps.release.outputs.body_file }}
```

Incorrect usage: hand-building an absolute path such as `/github/workspace/release_body.md`. `body_file` already gives a workspace-relative path, so use it as is.

Outputs are written through `GITHUB_OUTPUT`; the deprecated `set-output` command is not used.

## Version and changelog rules

- The `v` prefix may be omitted from inputs; outputs always use lowercase `v`.
- Supported formats: `vX.Y.Z`, `vX.Y.Z-rc.N`, `vX.Y.Z-beta.N`, `vX.Y.Z-alpha.N`, `vX.Y.Z-nightly.YYYYMMDD`, and `vYYYYMMDDHHmmss`.
- `vYYYYMMDDHHmmss` (e.g. `v20261202164234`) is treated as a stable release and sorted by its 14-digit timestamp value; it can coexist with historical three-part versions and be considered when falling back to a baseline.
- Version numbers are compared numerically, not as strings.
- Prefer the largest earlier tag in the same channel; when a stable release has no earlier stable release, fall back to an earlier `nightly` → `rc` → `beta` → `alpha` in that order.
- When a prerelease has no baseline in the same channel, fall back through lower prerelease channels, then an earlier `nightly`, and finally an earlier stable release (`rc` → `beta` → `alpha` → `nightly` → stable; `nightly` → `rc` → `beta` → `alpha` → stable), choosing the largest version at each level. A `nightly` with the same core version is newer than same-core `rc` / `beta` / `alpha` and cannot serve as their baseline.
- As a result, `v1.0.0` can use `v1.0.0-rc.2` as its baseline instead of failing because no earlier stable release exists.
- When the repository has no comparable tag, output the first-release body; customize it with `first_release`, or use the built-in "First release" text.
- When other version tags exist but no earlier baseline can be found, fail rather than generate an incorrect changelog range.
- Changelog format is consistent with the [cnbcool/changelog](https://cnb.cool/cnb/plugins/cnbcool/changelog) plugin (based on conventional-changelog's angular preset), with GitHub-style links.
- Commits are grouped by Conventional Commits type: `feat` → `Features`, `fix` → `Bug Fixes`, `perf` → `Performance Improvements`, `revert` → `Reverts`, `docs` → `Documentation`, `style` → `Styles`, `refactor` → `Code Refactoring`, `test` → `Tests`, `build` → `Build System`, `ci` → `Continuous Integration`; commits without a recognized type prefix (including `feat!:` with an exclamation mark) go to `Others`, while `chore` and other unrecognized types use the type name as the group name.
- Each entry contains a short commit link, scope, description, and author:

  ```markdown
  - [[`a1b2c3d`](https://github.com/o/r/commit/<SHA>)] **- api:** Add login page (Jane Doe) [#123](https://github.com/o/r/issues/123)
  ```

- `#123` is recognized as an issue link (`/issues/123`), and `PR-URL: #123` as a pull request link (`/pull/123`); PR references are listed before issue references; detection covers both commit titles and bodies.
- `BREAKING CHANGE: description` in commit footers is collected into a final `### BREAKING CHANGES` section (`BREAKING-CHANGE` is not recognized).
- Groups are sorted by name (ASCII case-insensitive); within a group, commits without a scope come first, followed by sorting by scope and description.
- Each group shows at most 50 entries by default (`changelog_limit`); excess entries are summarized at the end of the body along with a GitHub compare link (`{repo_url}/compare/{base_tag}...{current_tag}`, falling back to `HEAD` when the current tag is empty); `0` hides individual entries.

## Release artifacts

`release` mode reads files in `artifact_dir`. Supported extensions are:

Archives: `.tar.gz`, `.tgz`, `.tar.xz`, `.txz`, `.tar.zst`, `.tzst`, `.tar`, `.gz`, `.xz`, `.zip`, `.app.zip`, `.exe.zip`

Packages: `.deb`, `.rpm`, `.apk`, `.ipk`, `.pkg.tar.zst`, `.snap`, `.AppImage`, `.xbps`, `.fpk`, `.dmg`, `.pkg`, `.exe`, `.msix`, `.msi`, `.nupkg`

This covers the common GoReleaser (nfpm, snapcraft, chocolatey) and Wake / wails3 formats. Recommended filenames include the application name, platform, and architecture, for example:

```text
App-linux-amd64.tar.gz
App-linux-arm64.tar.gz
App-windows-amd64.exe.zip
App-windows-amd64-install.exe
App-windows-amd64-installer.exe
App-windows-amd64.exe
App-darwin-arm64.zip
App-darwin-arm64.app.zip
App-darwin-arm64.dmg
App-arm64.fpk
FnMusicSync-0.1.34-linux-amd64.fpk
App-arm64.xbps
App-windows-amd64.msix
App-linux-amd64.snap
```

Detection rules:

- `linux`, `windows`, and `darwin` are displayed as Linux, Windows, and macOS.
- `amd64` / `x86_64` is displayed as `x86_64`; `arm64` / `aarch64` is displayed as `ARM64`; GoReleaser architecture names such as `386`, `arm`, `armv6`, `armv7`, `ppc64`, `ppc64le`, `s390x`, `riscv64`, `loong64`, and `mips*` are also recognized; an unrecognized architecture is displayed as `-`.
- `.deb`, `.rpm`, `.apk`, `.ipk`, `.pkg.tar.zst`, `.AppImage`, `.xbps`, and `.snap` are displayed as Linux artifacts by default.
- `.exe`, `.exe.zip`, `.zip`, `.msix`, `.msi`, and `.nupkg` are displayed as Windows artifacts by default.
- `.dmg`, `.pkg`, and `.app.zip` are displayed as macOS artifacts by default.
- An `.exe` filename ending with `-install` / `-installer` is shown as a Windows installer (text "Windows 安装程序（exe，双击安装）", overridable via `DESC_WINDOWS_INSTALLER`).
- `.app.zip` is displayed as a macOS app package (text "macOS 应用包（zip，解压得到 {APP}.app）", overridable via `DESC_MACOS_ZIP`), for example Wake's `CertFlow-1.0.0-rc.6-darwin-amd64.app.zip`.
- `.fpk` is always displayed as a fnOS artifact; a filename containing a `linux` segment (for example `App-0.1.34-linux-amd64.fpk`) is not treated as Linux.
- `.dmg` is displayed as a macOS disk image (text "macOS 安装镜像（dmg，拖入 Applications）", overridable via `DESC_MACOS_DMG`).
- For multi-component projects, use `artifact_layout: triplet`; the first segment of the filename is used as the component name.

If `SHA256SUMS` exists in the artifact directory, verification commands are appended to the Release body for the platforms actually present (Linux, macOS, Windows; fnOS uses Linux's `sha256sum`). If no recognizable artifacts are found, `release` mode fails.

Icon columns in the download table are opt-in via `download_icons` (disabled by default, leaving the table unchanged); separate multiple icon names with commas, and unknown names fail validation:

```yaml
download_icons: downloads,virustotal
```

Two icons are supported; enable either or both, and columns follow the configured order:

- `downloads`: renders a live shields.io download-count badge for each artifact in the download table, using `https://img.shields.io/github/downloads/<owner>/<repo>/<tag>/<file>?displayAssetName=false` (the parameter drops the file-name suffix so only the count is shown). It also appends a `Downloads` row to the release info table with the combined download count of the current release (`.../<tag>/total`). shields.io queries GitHub Releases data when the page is opened, so generating the body before uploading assets is fine; the Action itself never calls the GitHub API and needs no token.
- `virustotal`: adds a `安全扫描` (security scan) column before the description column, looks up each artifact's SHA-256 by file name in `artifact_dir/SHA256SUMS`, and renders a VirusTotal icon linking to `https://www.virustotal.com/gui/file/<SHA-256>`. If `SHA256SUMS` is missing or has no valid 64-character hash for an artifact, that cell stays empty. The Action does not call the VirusTotal API or upload files; the release pipeline must upload artifacts before generating the body.

`downloads` needs a resolvable GitHub repository: `GITHUB_REPOSITORY` first, then an `owner/repo` extracted from a `github.com` URL in `repo_url` or `download_base`. When it cannot be resolved (for example on CNB or when `download_base` points to a custom distribution host), the download cells stay empty and the release info table omits the downloads row, while the rest of the body is generated as usual. Future icons can be added by extending the `download_icons` whitelist and its renderer without adding new parameters.

Artifact descriptions can be overridden with `DESC_*` environment variables, such as `DESC_LINUX_DEB`, `DESC_LINUX_TARGZ`, `DESC_LINUX_XBPS`, `DESC_WINDOWS_EXE`, `DESC_WINDOWS_MSIX`, `DESC_WINDOWS_ZIP`, `DESC_MACOS_ZIP`, `DESC_MACOS_DMG`, and `DESC_FNOS_FPK`. Templates support the `{APP}` and `{EXT}` placeholders. Platform/extension combinations without dedicated text use `DESC_FALLBACK`, which defaults to `{APP} 安装包（{EXT}）` instead of an empty cell.

Use `artifact_exclude` and `artifact_exclude_prefix` to omit artifacts from the download table. Both accept comma-separated values and only affect the table; they never move or delete files:

```yaml
artifact_exclude: App-linux-amd64.tar.gz,app-debug-linux-amd64.tar.gz  # exact file names
artifact_exclude_prefix: App-debug,App-internal-                      # file names starting with any value
```

Defaults are `artifact_exclude: SHA256SUMS,BUILD_TIME,GIT_COMMIT` and `artifact_exclude_prefix: updater-`, used when a value is unset or empty. An explicit value replaces the default list entirely; it is not merged.

`artifact_exclude` requires complete file names; prefixes only work with `artifact_exclude_prefix`. If the rules exclude every artifact, `release` mode fails with an error stating that all artifacts were excluded.

## Permissions and troubleshooting

- Declare `permissions: contents: read` and avoid granting unnecessary write permissions.
- Use `actions/checkout@v4` with `fetch-depth: 0` so tags and commit history can be read completely.
- `fetch_tags: true` reuses the checked-out repository's Git credentials to fetch remote tags; set it to `false` for offline scenarios.
- Failures while fetching tags or completing history only produce warnings; local data is used. For a complete baseline, check remote access and the local repository state.
- `version` must be a concrete version; `nightly` is not automatically resolved to a date version; timestamp versions must be 14 digits, e.g. `v20261202164234`.
- An invalid `commit`, version, URL, or step output containing a newline causes the Action to exit with a non-zero status.
- The Action only generates a local body file; it does not create Releases, delete tags, or modify the remote repository.

## Local development

Requires Go 1.27.4 or newer.

```bash
go build -o release-changelog-action .
go test ./...
```

For local runs, set `INPUT_*` environment variables and specify the step output file with `GITHUB_OUTPUT`:

```bash
INPUT_MODE=changelog \
INPUT_VERSION=v1.2.3 \
GITHUB_WORKSPACE="$PWD" \
GITHUB_SERVER_URL=https://github.com \
GITHUB_REPOSITORY=dtapps/release-changelog-action \
GITHUB_SHA="$(git rev-parse HEAD)" \
GITHUB_OUTPUT="$PWD/github-output" \
INPUT_FETCH_TAGS=false \
INPUT_FETCH_HISTORY=false \
go run .
```

## Use as a Go library

The core logic is in `pkg/changelog`. It does not read `INPUT_*` / `GITHUB_*` environment variables and can be called directly from other Go programs:

```go
import "github.com/dtapps/release-changelog-action/pkg/changelog"

version, err := changelog.ParseVersion("v1.2.3")
if err != nil {
    return err
}
repo := changelog.NewGitRepository("/path/to/repo")
result, err := changelog.BuildRelease(repo, version, changelog.Options{
    RepoURL:        "https://github.com/o/r",
    CommitURL:      "https://github.com/o/r/commit",
    DownloadBase:   "https://github.com/o/r/releases/download/v1.2.3",
    StableURL:      "https://github.com/o/r/releases",
    ArtifactDir:    "dist",
    ArtifactLayout: "single",
    ChangelogLimit: 50,
})
if err != nil {
    return err
}
body, err := changelog.RenderRelease(result)
```

- `changelog.BuildChangelog` generates only the changelog content; `changelog.BuildRelease` additionally collects artifacts and generates release information, which `changelog.RenderRelease` renders into the full body.
- Version parsing, baseline tag selection, Git reads, artifact detection, and time formatting are all in `pkg/changelog`; the `Repository` interface can be replaced with a custom implementation for easier testing.
- `INPUT_*` / `GITHUB_*` environment variables, configuration file loading, and entry-point logic remain in the `main` package and serve only Action execution.

## License

MIT License

## Star history

[![Star history](https://api.star-history.com/chart?repos=dtapps/release-changelog-action&type=date&legend=top-left)](https://www.star-history.com/?repos=dtapps%2Fskills&type=date&legend=top-left)

## Downloads chart

[![Downloads chart](https://release-monitor.com/chart/dtapps/release-changelog-action.svg?stable=5)](https://release-monitor.com/#/dtapps/release-changelog-action)
