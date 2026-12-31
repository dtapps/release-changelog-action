# release 模式示例

生成完整 GitHub Release 正文：发布信息、下载表格、校验说明和更新内容。输出格式与产物规则见 [../references/release-mode.md](../references/release-mode.md)。

## 生成 Release 并发布

```yaml
permissions:
  contents: read

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: 构建产物
        run: ./build.sh && ls -lh dist

      - name: 生成 Release 正文
        id: release
        uses: dtapps/release-changelog-action@main
        with:
          mode: release
          version: ${{ github.ref_name }}
          artifact_dir: dist
          artifact_layout: single
          changelog_limit: 50
          fetch_tags: false

      - name: 发布 Release
        uses: softprops/action-gh-release@v2
        with:
          body_path: ${{ steps.release.outputs.body_file }}
          files: dist/*
```

- `body_path` 直接使用 `body_file` 步骤输出，不要手动拼接路径。
- `artifact_count` 输出为识别到的产物数量，可用于发布前断言：

```yaml
- name: 校验产物数量
  env:
    ARTIFACT_COUNT: ${{ steps.release.outputs.artifact_count }}
  run: test "$ARTIFACT_COUNT" -gt 0
```

## 多组件产物（triplet）

```yaml
- name: 生成多组件 Release 正文
  uses: dtapps/release-changelog-action@main
  with:
    mode: release
    version: ${{ github.ref_name }}
    artifact_dir: dist
    artifact_layout: triplet
    fetch_tags: false
```

文件名第一段作为组件名，例如 `backend-linux-amd64.tar.gz`、`frontend-windows-amd64.exe.zip`，下载表格为「组件 / 平台 / 架构 / 文件 / 大小 / 说明」六列。

## 排除部分制品

```yaml
- name: 生成 Release 正文
  uses: dtapps/release-changelog-action@main
  with:
    mode: release
    version: ${{ github.ref_name }}
    artifact_dir: dist
    artifact_exclude: App-linux-amd64.tar.gz
    artifact_exclude_prefix: App-debug,App-internal-
    fetch_tags: false
```

- `artifact_exclude` 按完整文件名精确排除，`artifact_exclude_prefix` 按文件名前缀排除，多个值用英文逗号分隔。
- 规则只影响下载表格，不删除文件；全部产物被排除时本步骤失败。
- 未配置时默认排除 `SHA256SUMS`、`BUILD_TIME`、`GIT_COMMIT` 和以 `updater-` 开头的文件；显式配置会整体替换默认值。

## 配置文件方式

```yaml
- name: 生成 Release 正文
  uses: dtapps/release-changelog-action@main
  with:
    mode: release
    version: ${{ github.ref_name }}
    config_file: .github/release-changelog.yml
```

配置文件示例见仓库根目录 `release-changelog.release.example.yml`、`release-changelog.example.yml`。

## 场景六：开启 VirusTotal 图标列

流水线先上传产物到 VirusTotal，再通过 `download_icons: virustotal` 在下载表格的「说明」列前显示 `安全扫描` 列。图标链接由 `dist/SHA256SUMS` 中对应文件的 SHA-256 生成，无需传哈希参数。

```yaml
- name: 生成 Release 正文
  uses: dtapps/release-changelog-action@main
  with:
    mode: release
    version: ${{ github.ref_name }}
    artifact_dir: dist
    download_icons: virustotal
    fetch_tags: false
```

`dist/SHA256SUMS` 含 `<64位SHA-256> App-linux-amd64.tar.gz` 时，下载表格为：

```markdown
| 平台 | 架构 | 文件 | 大小 | 安全扫描 | 说明 |
| --- | --- | --- | --- | --- | --- |
| Linux | x86_64 | [App-1.1.0-linux-amd64.tar.gz](下载地址) | 16M | [![VirusTotal](https://img.shields.io/endpoint?url=https%3A%2F%2Fstats.dtapp.net%2Fvt%2F<SHA-256>.json&style=flat-square&logo=virustotal&label=)](https://www.virustotal.com/gui/file/<SHA-256>) | Linux 通用包（tar.gz，解压即用） |
```

未开启 `download_icons` 或 `SHA256SUMS` 中缺少该制品的有效哈希时，不渲染图标；后续新增图标也通过 `download_icons` 逗号列表开启，不新增参数。

## 场景七：开启下载统计

通过 `download_icons: downloads` 在下载表格追加「下载」列，并在「发布信息」表追加当前版本合计下载量。徽章由 shields.io 在页面打开时实时统计 GitHub Releases 附件下载量，因此不需要在发布后重新生成正文，也不影响「先生成正文、后上传附件」的顺序；单文件徽章带 `displayAssetName=false`，只显示数量、不带文件名后缀。

```yaml
- name: 生成 Release 正文
  uses: dtapps/release-changelog-action@main
  with:
    mode: release
    version: ${{ github.ref_name }}
    artifact_dir: dist
    download_icons: downloads,virustotal
    fetch_tags: false
```

仓库标识来自 `GITHUB_REPOSITORY`，也可由 `repo_url` / `download_base` 中的 `github.com` 地址推导。表头与单元格示例：

```markdown
| 平台 | 架构 | 文件 | 大小 | 下载 | 安全扫描 | 说明 |
| --- | --- | --- | --- | --- | --- | --- |
| Linux | x86_64 | [App-1.1.0-linux-amd64.tar.gz](下载地址) | 16M | ![下载量](https://img.shields.io/github/downloads/o/r/v1.1.0/App-1.1.0-linux-amd64.tar.gz?style=flat-square&label=&displayAssetName=false) | [![VirusTotal](...)](https://www.virustotal.com/gui/file/<SHA-256>) | Linux 通用包（tar.gz，解压即用） |
```

`issue` / `discussions` 模式的发布信息表在开启 `downloads` 时同样输出合计下载量行；在 CNB 等解析不出 GitHub 仓库的环境中，下载统计单元格留空且不输出下载量行，其余正文正常生成。
