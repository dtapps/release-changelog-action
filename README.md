# release-changelog-action

[![GitHub 访问](https://visitor-badge.laobi.icu/badge?page_id=github/dtapps/release-changelog-action)](https://github.com/dtapps/release-changelog-action) [![GitHub 最新版本](https://img.shields.io/github/v/release/dtapps/release-changelog-action?style=flat)](https://github.com/dtapps/release-changelog-action/releases) [![GitHub 距离上次发布](https://img.shields.io/github/release-date/dtapps/release-changelog-action)](https://github.com/dtapps/release-changelog-action) [![GHCR 拉取次数](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fghcr-badge.elias.eu.org%2Fapi%2Fdtapps%2Frelease-changelog-action%2Frelease-changelog-action&query=downloadCount&label=ghcr%20pulls&logo=docker&logoColor=white&color=2496ed)](https://github.com/dtapps/release-changelog-action/pkgs/container/release-changelog-action) [![GitHub Release 下载数](https://img.shields.io/github/downloads/dtapps/release-changelog-action/total?logo=github&color=blue)](https://github.com/dtapps/release-changelog-action/releases) [![GitHub 仓库年龄](https://img.shields.io/github/created-at/dtapps/release-changelog-action)](https://github.com/dtapps/release-changelog-action) [![Go 版本](https://img.shields.io/github/go-mod/go-version/dtapps/release-changelog-action?style=flat)](https://go.dev/) [![许可证](https://img.shields.io/github/license/dtapps/release-changelog-action?style=flat)](LICENSE)

在 GitHub Actions 中根据 Git Tag 和提交记录生成更新内容，并生成可直接用于 GitHub Release、Issue 或 Discussions 的正文。

- `changelog`：生成 Markdown 更新内容。
- `release`：生成包含版本、提交、构建时间、下载附件和校验说明的 Release 正文。
- `issue`：生成 issue 正文，先输出发布信息（版本、发布类型、提交、构建时间），再拼接完整更新内容，不包含下载和校验部分。
- `discussions`：与 `issue` 完全一致，用于生成 GitHub Discussions 正文。
- 自动推导仓库地址、下载地址、提交链接和当前提交 SHA。
- 不创建、删除或移动 Release / Git Tag。
- 免构建：Composite Action 运行时按平台（linux / darwin / windows）自动下载对应 Release 归档里的静态二进制。

## 快速开始

### 生成更新内容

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

      - name: 生成更新内容
        id: changelog
        uses: dtapps/release-changelog-action@main
        with:
          mode: changelog
          version: ${{ github.ref_name }}
          fetch_tags: false

      - name: 查看输出文件
        env:
          BODY_FILE: ${{ steps.changelog.outputs.body_file }}
        run: cat "$BODY_FILE"
```

### 生成 Release 正文

先将待发布的压缩包或安装包放入 `dist/`，再运行 Action。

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

      - name: 准备发布产物
        run: |
          mkdir -p dist
          printf 'artifact\n' > dist/App-linux-amd64.tar.gz

      - name: 生成 Release 正文
        id: release
        uses: dtapps/release-changelog-action@main
        with:
          mode: release
          version: ${{ github.ref_name }}
          artifact_dir: dist
          fetch_tags: false

      - name: 上传正文附件
        uses: actions/upload-artifact@v4
        with:
          name: release-body
          path: ${{ steps.release.outputs.body_file }}
```

生产环境建议将 `@main` 替换为已验证的版本 Tag 或 commit SHA。

### 生成 issue 正文

先输出发布信息，再拼接完整更新内容，可直接作为 GitHub Issue 正文。

```yaml
- name: 生成 issue 正文
  id: issue
  uses: dtapps/release-changelog-action@main
  with:
    mode: issue
    version: ${{ github.ref_name }}
    fetch_tags: false
```

`discussions` 模式与 `issue` 完全一致，把 `mode` 改成 `discussions` 即可。

## 输入

GitHub Actions 会将 `with` 参数转换为 `INPUT_*` 环境变量。布尔值使用 `true` / `false`。

| 参数                      | 类型    | 默认值                                   | 说明                                                                                                                                         |
|---------------------------|---------|------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------|
| `mode`                    | string  | 无，必填                                 | 输出模式：`changelog`（仅变更内容）/ `release`（完整 Release 正文）/ `issue`（发布信息 + 变更内容）/ `discussions`（同 `issue`）             |
| `version`                 | string  | 无，必填                                 | 当前版本，接受 `vX.Y.Z`、`vX.Y.Z-rc.N`、`vX.Y.Z-beta.N`、`vX.Y.Z-alpha.N`、`vX.Y.Z-nightly.YYYYMMDD`、`vYYYYMMDDHHmmss`；省略 `v` 时自动补齐 |
| `cli_version`             | string  | `latest`                                 | 要执行的 CLI 版本，填 Release tag（如 `v1.2.3`）；`latest` 表示最新正式版                                                                    |
| `config_file`             | string  | `.github/release-changelog.{yml,yaml}`   | 配置文件路径，相对 `workspace`，只支持 `.yml` / `.yaml`；未传值时依次尝试默认 `.yml`、`.yaml`，都不存在则静默跳过；显式指定但不存在时失败    |
| `workspace`               | string  | `GITHUB_WORKSPACE`                       | Git 仓库目录；未设置 GitHub 环境变量时为 `.`                                                                                                 |
| `out_file`                | string  | `release_body.md`                        | 正文输出文件，相对路径基于 `workspace`                                                                                                       |
| `repo_url`                | string  | `GITHUB_SERVER_URL/GITHUB_REPOSITORY`    | 仓库页面地址                                                                                                                                 |
| `download_base`           | string  | `{repo_url}/releases/download/{version}` | 附件下载地址前缀                                                                                                                             |
| `stable_url`              | string  | `{repo_url}/releases`                    | 最新正式版页面地址                                                                                                                           |
| `commit_url`              | string  | `{repo_url}/commit`                      | 提交详情页地址前缀                                                                                                                           |
| `commit`                  | string  | `GITHUB_SHA`                             | 发布提交，只接受 40 位小写十六进制 SHA                                                                                                       |
| `build_time`              | string  | 当前本地时区；无法获取时 UTC             | 构建时间；支持 RFC3339、`YYYY-MM-DD HH:mm:ss`、`YYYY-MM-DD`，正文统一输出 `YYYY-MM-DD HH:mm:ss ±HH:MM (时区名)`                              |
| `artifact_dir`            | string  | `dist`                                   | 发布产物目录，相对路径基于 `workspace`                                                                                                       |
| `artifact_layout`         | string  | `single`                                 | 产物表格布局：`single`（单组件）/ `triplet`（多组件，文件名第一段作为组件名）                                                                |
| `artifact_exclude`        | string  | `SHA256SUMS,BUILD_TIME,GIT_COMMIT`       | 不进下载表格的完整文件名，多个用英文逗号分隔；只做精确匹配，未配置或配置为空时使用默认值                                                     |
| `artifact_exclude_prefix` | string  | `updater-`                               | 不进下载表格的文件名前缀，多个用英文逗号分隔；文件名以任一项开头即排除，未配置或配置为空时使用默认值                                         |
| `download_icons`          | string  | `""`                                     | 下载表格启用的图标列，多个用英文逗号分隔；支持 `downloads`（实时下载量）、`virustotal`，未配置或配置为空时不显示图标列                       |
| `changelog_limit`         | integer | `50`                                     | 每个提交分组最多展示的条数，`0` 表示不展示具体条目                                                                                           |
| `first_release`           | string  | 内置「首次发布」文案                     | 首次发布（没有更早的基准 Tag）时的正文文案；支持多行文本，留空使用内置文案                                                                   |
| `fetch_tags`              | boolean | `true`                                   | 是否尽力执行 `git fetch --tags --quiet --force`                                                                                              |
| `fetch_history`           | boolean | `true`                                   | 浅克隆时是否尽力补全 Git 历史                                                                                                                |

`repo_url` 未显式设置时，Action 会从 `GITHUB_SERVER_URL` 和 `GITHUB_REPOSITORY` 自动生成，因此兼容 GitHub.com 和 GitHub Enterprise。

离线渲染 Release 正文时，可以不提供 `repo_url`，但必须同时提供 `download_base` 和 `commit_url`。`issue` / `discussions` 模式与 `changelog` 一样不要求发布产物，可以离线运行；提供 `repo_url` 时会自动推导提交链接和稳定版地址。

## 配置文件

除 `with` 参数外，Action 支持 YAML 配置文件（只支持 `.yml` / `.yaml`）。`config_file` 未传值时依次尝试默认路径 `.github/release-changelog.yml`、`.github/release-changelog.yaml`，都不存在就跳过；也可以通过 `config_file` 指定其它路径。

- 顶层键为全局配置，对所有模式生效；`changelog` / `release` / `issue` / `discussions` 为模式细分配置，只在对应模式下生效。
- 优先级：`with` 参数 > 配置文件的 mode 细分 > 配置文件全局 > 内置默认值。
- 可配置项与参数表一致：`out_file`、`repo_url`、`download_base`、`stable_url`、`commit_url`、`commit`、`build_time`、`artifact_dir`、`artifact_layout`、`artifact_exclude`、`artifact_exclude_prefix`、`download_icons`、`changelog_limit`、`first_release`、`fetch_tags`、`fetch_history`；`mode`、`version`、`workspace`、`config_file` 只能通过 `with` 传入。
- 未知键会解析失败；完整示例见仓库根目录 `release-changelog.example.yml`，另有 `release-changelog.changelog.example.yml`、`release-changelog.release.example.yml` 和 `release-changelog.issue.example.yml`。
- 配置文件不是必需的：两个默认扩展名都不存在、文件为空或只有注释时都按未配置处理，回落到内置默认值。

```yaml
# .github/release-changelog.yml
out_file: release_body.md      # 全局配置
changelog_limit: 50
fetch_tags: true
changelog:
  out_file: LATEST_CHANGELOG.md   # changelog 模式细分，优先于全局
release:
  repo_url: https://github.com/dtapps/release-changelog-action
  artifact_dir: dist
  artifact_layout: single
issue:
  out_file: issue_body.md         # issue 模式细分，优先于全局
discussions:
  out_file: discussion_body.md    # discussions 模式细分，与 issue 一致
```

实际使用的配置文件路径会打印在开始执行前的 `config_file=` 行中，为空表示没有读取配置文件。

## 输出

所有模式都会在开始执行前把解析后的输入参数打印到标准错误输出，便于核对 CI 注入的配置；标准输出只用于正文。

通过 `${{ steps.<step-id>.outputs.<output-name> }}` 读取。

| 输出             | 模式                                | 说明                                                                         |
|------------------|-------------------------------------|------------------------------------------------------------------------------|
| `body_file`      | 全部                                | 生成的 Markdown 文件路径；工作区内为相对 `GITHUB_WORKSPACE` 的路径           |
| `version`        | 全部                                | 变更内容的结束版本（当前版本号）                                             |
| `previous_tag`   | 全部                                | 变更内容的开始版本（选中的基准 Tag）；首次发布时为空                         |
| `commit_count`   | 全部                                | 上个 Tag 到当前提交之间的提交数                                              |
| `artifact_count` | 全部                                | Release 模式识别的产物数量；`changelog` / `issue` / `discussions` 模式为 `0` |
| `build_time`     | `release` / `issue` / `discussions` | 带时区的构建时间，例如 `2026-11-28 13:11:46 +08:00 (Asia/Shanghai)`          |
| `build_date`     | `release` / `issue` / `discussions` | 按运行时区转换后的构建日期，格式为 `YYYY-MM-DD`                              |

正文中的 `构建时间` 与 `build_time` 输出使用同一格式：`YYYY-MM-DD HH:mm:ss ±HH:MM (时区名)`，其中 `±HH:MM` 是相对 UTC 的偏移；UTC 会显示为 `+00:00 (UTC)`。

### `body_file` 路径

`body_file` 返回的是 Runner 工作区内的**相对路径**（使用 `/` 分隔），默认值为 `release_body.md`，即仓库根目录下的 `release_body.md`。设置 `out_file: dist/release_body.md` 时，`body_file` 为 `dist/release_body.md`。

正确用法：直接把步骤输出传给后续步骤，不要手动拼接路径。

```yaml
- uses: softprops/action-gh-release@v2
  with:
    body_path: ${{ steps.release.outputs.body_file }}
```

错误用法：手动拼接绝对路径，例如 `/github/workspace/release_body.md`。`body_file` 已经给出相对工作区的路径，直接使用即可。

输出通过 `GITHUB_OUTPUT` 写入，不使用已弃用的 `set-output` 命令。

## 版本与更新内容规则

- 输入可省略 `v` 前缀；输出统一使用小写 `v`。
- 支持 `vX.Y.Z`、`vX.Y.Z-rc.N`、`vX.Y.Z-beta.N`、`vX.Y.Z-alpha.N`、`vX.Y.Z-nightly.YYYYMMDD` 和 `vYYYYMMDDHHmmss`。
- `vYYYYMMDDHHmmss`（如 `v20261202164234`）按正式版处理，使用 14 位时间戳数值参与排序；可与历史三段版本共存并回退选择基准。
- 版本号按数字比较，不使用字符串排序。
- 优先选择同渠道且版本更早的最大 Tag；正式版没有更早正式版时，依次回退到更早的 `nightly` → `rc` → `beta` → `alpha`。
- 预发布版本找不到同渠道基准时按渠道阶梯回退，依次尝试更低的预发布渠道，再兜底更早的 `nightly`，最后回退正式版（`rc` → `beta` → `alpha` → `nightly` → 正式版，`nightly` → `rc` → `beta` → `alpha` → 正式版），同级取版本最大。同核心 `nightly` 比同核心 `rc` / `beta` / `alpha` 更新，不能作为它们的基准。
- 因此 `v1.0.0` 可以直接以 `v1.0.0-rc.2` 作为基准，不会因为「没有更早的正式版」而报错。
- 仓库没有任何可比较 Tag 时输出首次发布正文，可通过 `first_release` 自定义，默认「首次发布」。
- 仓库存在其他版本 Tag，但找不到更早基准时失败，避免生成错误的更新范围。
- 更新内容格式与 [cnbcool/changelog](https://cnb.cool/cnb/plugins/cnbcool/changelog) 插件保持一致（基于 conventional-changelog 的 angular preset），链接结构为 GitHub 地址。
- 按 Conventional Commits 类型分组：`feat` → `Features`、`fix` → `Bug Fixes`、`perf` → `Performance Improvements`、`revert` → `Reverts`、`docs` → `Documentation`、`style` → `Styles`、`refactor` → `Code Refactoring`、`test` → `Tests`、`build` → `Build System`、`ci` → `Continuous Integration`；无类型前缀的提交（包括 `feat!:` 这类带感叹号的写法）归入 `Others`，`chore` 和其它无法识别的类型直接以类型名作为分组名。
- 每条记录包含短提交链接、scope、描述和作者，格式为：

  ```markdown
  - [[`a1b2c3d`](https://github.com/o/r/commit/<SHA>)] **- api:** 添加登录页 (张三) [#123](https://github.com/o/r/issues/123)
  ```

- `#123` 会被识别为 issue 链接（`/issues/123`），`PR-URL: #123` 会被识别为 PR 链接（`/pull/123`），PR 引用排在 issue 引用前面；识别范围包括提交标题和正文。
- 提交 footer 中的 `BREAKING CHANGE: 说明` 会汇总到末尾的 `### BREAKING CHANGES` 分组（不识别 `BREAKING-CHANGE`）。
- 分组按名称排序（ASCII 大小写不敏感），组内先无 scope 提交、再按 scope 和描述排序。
- 每个分组默认最多展示 50 条（`changelog_limit`），超出数量会在正文末尾汇总，并附上 GitHub compare 链接（`{repo_url}/compare/{基准Tag}...{当前版本Tag}`，当前版本为空时回退 `HEAD`）；`0` 表示不展示具体条目。

## Release 产物

`release` 模式读取 `artifact_dir` 中的文件，支持以下扩展名：

归档：`.tar.gz`、`.tgz`、`.tar.xz`、`.txz`、`.tar.zst`、`.tzst`、`.tar`、`.gz`、`.xz`、`.zip`、`.app.zip`、`.exe.zip`

安装包：`.deb`、`.rpm`、`.apk`、`.ipk`、`.pkg.tar.zst`、`.snap`、`.AppImage`、`.xbps`、`.fpk`、`.dmg`、`.pkg`、`.exe`、`.msix`、`.msi`、`.nupkg`

覆盖 GoReleaser（含 nfpm、snapcraft、chocolatey）、Wake / wails3 的常见产物格式。推荐文件名包含应用名、平台和架构，例如：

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

识别规则：

- `linux`、`windows`、`darwin` 分别显示为 Linux、Windows、macOS。
- `amd64` / `x86_64` 显示为 `x86_64`；`arm64` / `aarch64` 显示为 `ARM64`；同时识别 GoReleaser 的 `386`、`arm`、`armv6`、`armv7`、`ppc64`、`ppc64le`、`s390x`、`riscv64`、`loong64`、`mips*` 等架构名；无法识别的架构显示 `-`。
- `.deb`、`.rpm`、`.apk`、`.ipk`、`.pkg.tar.zst`、`.AppImage`、`.xbps`、`.snap` 默认按 Linux 产物展示。
- `.exe`、`.exe.zip`、`.zip`、`.msix`、`.msi`、`.nupkg` 默认按 Windows 产物展示。
- `.dmg`、`.pkg`、`.app.zip` 默认按 macOS 产物展示。
- `.exe` 文件名带 `-install` / `-installer` 后缀时按 Windows 安装程序展示（文案「Windows 安装程序（exe，双击安装）」，可用 `DESC_WINDOWS_INSTALLER` 覆盖）。
- `.app.zip` 按 macOS 应用包展示（文案「macOS 应用包（zip，解压得到 {APP}.app）」，可用 `DESC_MACOS_ZIP` 覆盖），例如 Wake 的 `CertFlow-1.0.0-rc.6-darwin-amd64.app.zip`。
- `.fpk` 固定按 fnOS 产物展示；文件名即使包含 `linux` 段（例如 `App-0.1.34-linux-amd64.fpk`）也不会被判成 Linux。
- `.dmg` 按 macOS 安装镜像展示（文案「macOS 安装镜像（dmg，拖入 Applications）」，可用 `DESC_MACOS_DMG` 覆盖）。
- 多组件项目使用 `artifact_layout: triplet`，文件名第一段作为组件名。

如果产物目录存在 `SHA256SUMS`，Release 正文会按实际存在的平台追加校验命令（Linux、macOS、Windows；fnOS 使用 Linux 的 `sha256sum`）。没有可识别产物时，`release` 模式会失败。

下载表格的图标列通过 `download_icons` 按需开启（默认关闭，表格保持原样），多个图标用英文逗号分隔，未知图标名会校验报错：

```yaml
download_icons: downloads,virustotal
```

当前支持两个图标，可单独或同时开启，列顺序与配置顺序一致：

- `downloads`：在下载表格中为每个制品渲染 shields.io 的实时下载量徽章，徽章地址为 `https://img.shields.io/github/downloads/<owner>/<repo>/<tag>/<文件名>?displayAssetName=false`（该参数去掉徽章上的文件名后缀，只显示下载数量）；同时在「发布信息」表追加一行「下载量」，展示当前版本全部附件的合计下载量（`.../<tag>/total`）。统计由 shields.io 在页面打开时实时请求 GitHub Releases 数据，正文生成早于附件上传也不影响结果；Action 自身不调用 GitHub API、不需要 token。
- `virustotal`：在下载表格的「说明」列前追加「安全扫描」列（数据来自 VirusTotal），从 `artifact_dir/SHA256SUMS` 中按文件名查找该制品的 SHA-256，渲染指向 `https://www.virustotal.com/gui/file/<SHA-256>` 的 VirusTotal 图标；`SHA256SUMS` 不存在或其中没有该制品的有效 64 位哈希时该单元格留空。Action 不调用 VirusTotal API、不上传文件，需发布流水线在生成正文前完成上传。

`downloads` 需要能解析出 GitHub 仓库：优先使用 `GITHUB_REPOSITORY`，其次从 `repo_url` 或 `download_base` 中提取 `github.com` 地址的 `owner/repo`。无法解析时（例如在 CNB 等非 GitHub 环境运行，或 `download_base` 指向自定义分发地址）下载统计单元格留空、「发布信息」表不输出下载量行，其余内容照常生成。后续新增图标只需扩展 `download_icons` 支持项和对应渲染器，无需新增参数。

可通过 `DESC_*` 环境变量覆盖制品说明，例如 `DESC_LINUX_DEB`、`DESC_LINUX_TARGZ`、`DESC_LINUX_XBPS`、`DESC_WINDOWS_EXE`、`DESC_WINDOWS_MSIX`、`DESC_WINDOWS_ZIP`、`DESC_MACOS_ZIP`、`DESC_MACOS_DMG`、`DESC_FNOS_FPK`。模板支持 `{APP}` 和 `{EXT}` 占位符。没有专门文案的平台/扩展名组合使用 `DESC_FALLBACK`，默认是 `{APP} 安装包（{EXT}）`，不会显示为空白。

可用 `artifact_exclude` 和 `artifact_exclude_prefix` 把部分制品从下载表格中排除，两者都支持英文逗号分隔多个值，且只影响下载表格，不移动或删除文件：

```yaml
artifact_exclude: App-linux-amd64.tar.gz,app-debug-linux-amd64.tar.gz  # 完整文件名精确匹配
artifact_exclude_prefix: App-debug,App-internal-                      # 文件名以任一项开头即排除
```

默认值为 `artifact_exclude: SHA256SUMS,BUILD_TIME,GIT_COMMIT`、`artifact_exclude_prefix: updater-`；未配置或配置为空时自动使用。显式配置的值会整体替换默认值，不会和默认值合并。

`artifact_exclude` 必须是完整文件名，写前缀不会生效；需要按开头批量排除时使用 `artifact_exclude_prefix`。如果排除后没有剩余制品，`release` 模式会报错并提示规则已排除全部产物。

## 权限与排障

- 声明 `permissions: contents: read`，不要授予不必要的写权限。
- 建议使用 `actions/checkout@v4` 并设置 `fetch-depth: 0`，以便完整读取 Tag 和提交历史。
- `fetch_tags: true` 会复用检出仓库的 Git 凭据拉取远端 Tag；离线场景可设置为 `false`。
- 拉取 Tag 或补全历史失败只告警，继续使用本地数据；需要完整基准时应检查远端访问和本地仓库状态。
- `version` 必须是具体版本号，不会把 `nightly` 自动推导为日期版本；时间戳版本必须是 14 位数字，例如 `v20261202164234`。
- `commit` 非法、版本号非法、URL 非法或步骤输出值包含换行时，Action 以非零退出码结束。
- Action 只生成本地正文文件，不创建 Release、不删除 Tag、不修改远端仓库。

## 本地开发

需要 Go 1.27.4 及以上版本。

```bash
go build -o release-changelog-action .
go test ./...
```

本地运行时设置 `INPUT_*` 环境变量，并通过 `GITHUB_OUTPUT` 指定步骤输出文件：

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

## 作为 Go 库引用

核心逻辑位于 `pkg/changelog`，不读取 `INPUT_*` / `GITHUB_*` 环境变量，可在其它 Go 程序中直接调用：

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

- `changelog.BuildChangelog` 只生成更新内容；`changelog.BuildRelease` 额外收集产物并生成发布信息，再由 `changelog.RenderRelease` 渲染完整正文。
- 版本解析、Tag 基准选择、Git 读取、产物识别与时间格式化都在 `pkg/changelog` 中，`Repository` 接口可替换为自定义实现便于测试。
- `INPUT_*` / `GITHUB_*` 环境变量、配置文件读取与入口逻辑仍保留在 `main` 包，只服务 Action 运行。

## 许可证

MIT License

## Star 走势

[![Star 走势](https://api.star-history.com/chart?repos=dtapps/release-changelog-action&type=date&legend=top-left)](https://www.star-history.com/?repos=dtapps%2Fskills&type=date&legend=top-left)

## 下载量统计图

[![下载量统计图](https://release-monitor.com/chart/dtapps/release-changelog-action.svg?stable=5)](https://release-monitor.com/#/dtapps/release-changelog-action)
