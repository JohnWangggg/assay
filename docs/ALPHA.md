# Assay 0.8.0-alpha Archive (Graduated into `v0.8.0`)

> **Note (2026-12-17):** The `0.8.0-alpha.1`–`alpha.4` local preview cycle documented below has graduated into **`v0.8.0`** (see [README](../README.md) / [README.zh.md](../README.zh.md) and [CHANGELOG](../CHANGELOG.md)). This page is kept as a historical record of the alpha testing workflow.

[中文](#中文内测) · [English](#english-preview) · [Field notes](experiments/2026-12-16-alpha-fieldwork.md)

## 中文内测

这个候选版用于本机试用。Homebrew 的 v0.7.0 仍然是稳定版。首次体验不需要安装、初始化或配置模型。

读取 Alma 记录后，按 `k` 复核一个技能。输入精确代号，可选填对应 `SKILL.md` 绝对路径。回车仅查看活动区，输入 `ARCHIVE` 才额外查看归档原始记录。输入 `READ` 重新授权这一次复核。在结果页按 `e` 查看原始位置。复核只读，不写入个人报告和比较摘要。[三组虚构对照](experiments/2026-12-16-skill-evidence.md)

在测试先行技能复核的活动区结果按 `v`，查看独立实践和缺失证据。可选本地标注表。[按同一份日志试两种标注](experiments/2026-12-16-independent-practice.md)

0.8.0-alpha.4 新增显式开关 `loop observe --trace-audit`（默认关闭，不改变既有 `learn` 与默认输出）：对 `claude-code`（含 2026 v2 元数据与子目录 `cwd`）、`omp` 与 `alma` 会话执行零 LLM 确定性轨迹审计，支持 Go、Python（含 `.venv/bin/pytest`）、JS/TS（`node --test`/`npm`/`bun`/`vitest`/`jest`）、Rust 与 Swift，输出中性编辑后验证覆盖统计并跨压缩边界保留显式 `unknown`；同步加固 `retro --upstream` 三方演进引擎以完整处理硬换行多行列表、新增章节、加粗守卫段与原地修订，并逐字留存 `## 本地覆盖`。[轨迹审计实测](experiments/2026-12-17-trace-audit-multilang.md) · [三方演进碰撞](experiments/2026-12-17-superpowers-v710-collision.md)

**从候选版源码启动**。在仓库根目录使用 `go.mod` 指定的 Go 版本。把 `--home` 指向单独的内测目录。首次构建可能需要下载 Go 依赖。

```bash
go run ./cmd/assay learn --lang zh --home "$HOME/.assay-alpha"
```

**从本地内测包启动**。在 Apple Silicon 电脑上，保持 `Memory-Collider-Alpha.command` 与 `assay` 同目录。双击启动器可直接打开中文首页，固定使用独立内测目录。通过 Finder 启动时，请明确填写工作区与项目，避免把终端默认位置误作项目。在解压目录运行 `./assay --version`，应显示 `0.8.0-alpha.4`。使用 `./assay learn --lang zh --home "$HOME/.assay-alpha"`。源码直接运行显示开发版本。不要把候选版复制到现有安装路径。

- 先按 `d` 看虚构案例，再按 `i` 看个人报告、`e` 查依据。看完演示再选择真实材料。
- 按 `1` 选择一个完整 Alma 导出文件或输入 `@alma`。在工作区根目录启动时，可填项目相对路径。也可输入 `/work | app` 表示 `/work/app`。输入精确线程 ID 后，`READ` 仅授权本次读取。使用可信的本机 Alma 安装。按 `2` 可加入一份本地手册。
- 按 `l` 打开常用项目。选择 `s`，填写一个不含私人信息的小写代号，查看提示后输入 `SAVE`。这会在选定的主目录下保存本地文件位置、项目范围和线程 ID。导出文件和手册属于私人材料。下次按 `l`、选编号、核对范围并输入 `READ`。项目、工作区、来源和线程以摘要前缀显示，代号请选自己能辨认的名字。取消不会读取会话或手册。资料有变时重新核对选择。用 `f` 选择要忘记的项目并按提示确认。
- 按 `n` 查看变化。单独的 `SAVE` 保存本次观察摘要。`LINK` 可关联已有决定。保存常用项目与保存观察摘要分别确认。重新打开同一范围后，按 `i` 仍能查看完整报告。按 `n`、`RESET`、`SAVE` 仅清除此份对照摘要。
- `m` 需要另选可信本机网关。默认的 `i` 和演示不调用模型。旧版 `retro` 等命令有各自的模型和写入规则。内测仅需 `learn`。

**回到稳定版**。退出内测进程，使用原来的终端和原有 `assay --version` 核对稳定版。单独的内测目录仍保留你确认过的记录。切换程序不会撤销你用其他命令另行写入的规则。不要把整个配置或私有账本上传到 issue。

## English preview

For test-first practice, press `v` after a live `k` review. [Compare the two labeled controls](experiments/2026-12-16-independent-practice.md). For opt-in zero-LLM trajectory auditing across Go, Python, JS/TS, Rust and Swift sessions (`claude-code`, `omp`, `alma`), add `--trace-audit` to `loop observe` ([multi-language validation](experiments/2026-12-17-trace-audit-multilang.md)); `retro --upstream` now handles wrapped bullets, new sections and in-place revisions while preserving local overrides ([superpowers v7.1.0 collision](experiments/2026-12-17-superpowers-v710-collision.md)).

On Apple Silicon the optional `Memory-Collider-Alpha.command` launcher opens the Chinese menu with a separate preview home. Keep it beside `assay`. Press `z` for English. When opening from Finder, specify your workspace explicitly.

Use this local candidate alongside the stable v0.7.0 installation. From the checkout, run `go run ./cmd/assay learn --lang en --home "$HOME/.assay-alpha"` with the Go version in `go.mod`. A source run displays a development version. In an unpacked local build, check `./assay --version` for `0.8.0-alpha.4`, then run `./assay learn --lang en --home "$HOME/.assay-alpha"`. Keep your existing executable and configuration in place.

1. Press `d`, `i`, then `e` to explore [a fictional review](experiments/2026-12-16-personal-review.md) without a model or setup. Then select your own material.
2. Use `1` to choose a complete export or `@alma`. Supply the project, exact thread and `READ`. A relative project uses the launch directory as its workspace. `/work | app` selects `/work/app`. Use a trusted local Alma CLI. Choose `2` to add a local guide.
3. Press `l`, `s`, enter a non-sensitive lowercase nickname and confirm with `SAVE`. The local shortcut retains paths, project scope and thread ID. On return use `l`, the number and `READ` after checking the selection. Choose a recognizable name because scope fields show hash prefixes. Recheck changed files. Use `f` in the shortcut menu to forget an entry.
4. `n` and `SAVE` separately store the [comparison checkpoint](experiments/2026-12-16-return-review.md). `LINK` associates a prior decision. `n`, `RESET`, `SAVE` clears just the selected comparison. `i` always opens the full report. `m` separately requests a trusted loopback gateway for optional ranking.
5. To switch back, quit the preview and use the stable executable in the original shell. Keep the separate preview home private. Changing executables does not reverse actions taken through other commands.

For feedback, describe which step took effort, which claim you could verify and one missed or repetitive suggestion. Leave out raw messages, local paths and identifiers. [Observation protocol](LEARNING_LOOP.md) · [Chinese reference](reference.zh.md) · [English reference](reference.en.md)
