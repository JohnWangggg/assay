<p align="center">
  <img src="docs/assets/assay.svg" alt="Assay · 本地优先的 AI 编程体检与防改坏守卫" width="100%" />
</p>

<h3 align="center">把外部方法论丢进真实工作化验，只留赚回成本的那一个。<br/>本地零 LLM 体检、一键可逆防改坏守卫、20K 技能截断预警与中英双语桌面应用。</h3>

<p align="center">
  <strong>本地优先 · 零云端上传 · 体检与守卫零 Token 消耗 · 中英双语自适应 · MIT 开源</strong>
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="#三种零门槛开始方式">快速开始</a> · <a href="docs/reference.zh.md#go-cli-详细参考">CLI 手册</a> · <a href="docs/examples/sample-outputs.md">实测报告</a> · <a href="docs/ROADMAP.md">路线图</a>
</p>

<p align="center">
  <a href="https://github.com/JohnWangggg/assay/actions/workflows/ci.yml"><img src="https://github.com/JohnWangggg/assay/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/JohnWangggg/assay/releases"><img src="https://img.shields.io/github/v/release/JohnWangggg/assay" alt="最新版本" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT 许可" /></a>
</p>

> **兼容工具：** Claude Code · Codex CLI · Cursor · OMP · OpenCode · Devin CLI · 可选 Nowledge Mem  
> **当前版本：** **`v0.8.1`** — 三卡片中英双语原生桌面应用（`Assay.app` / `assay ui`）、零参数 `assay check`、一键可逆守卫 `assay guard`、20K 技能截断预警与 Codex 支持。

---

## 为什么需要 Assay？

| 用 AI 写代码常见的坑 | 以前 | 现在（`v0.8.1`） |
|---|---|---|
| 助手改完代码跳过测试，或假装通过 | 线上出 Bug 才发现 | **`assay check`** — 5 秒零 LLM 输出大白话健康卡片 |
| 上游 `SKILL.md` 超过 20K 被宿主截断 | 关键规则被静默丢弃却毫无察觉 | 自动发出 **20K 体积截断预警** |
| 想加运行期防跳测守卫，又怕改坏全局配置或把 Agent 卡死 | 不敢手改配置文件 | **`assay guard on`** — 仅写项目旁路文件、自动备份、同规则连拦 2 次自动熔断、`guard off` 逐字节无痕恢复 |
| 上游 Skill 包更新冲掉自己的本地习惯 | 每次手动比对合并 | **`assay retro --upstream`** — 三方演化合并，完整保留 `## 本地覆盖` |
| 非技术朋友面对 30 个命令行参数无从下手 | 看一眼就放弃 | **原生三卡片桌面应用**（`Assay.app` / `assay ui`），双击即用、支持中英实时切换 |

<p align="center">
  <img src="docs/assets/ui-quickstart-zh.png" alt="Assay 三卡片原生桌面应用界面" width="92%" />
</p>

---

## 三种零门槛开始方式

### 1. 原生桌面应用（推荐新手与非技术朋友）

直接双击 **`Assay.app`**（或在终端运行 `assay ui`），不弹黑框终端、不记命令、不改全局设置，自动适配系统语言并支持侧边栏 `中文 / EN` 一键切换：

[下载 Apple Silicon 应用](https://github.com/JohnWangggg/assay/releases/tag/v0.8.1)（本地签名，未公证）。Homebrew 提供 CLI：`brew install --cask johnwangggg/tap/assay`，已安装则用 `brew upgrade --cask assay`。守卫需要宿主 PATH 中有 `assay`。遇到卡点请附快速开始侧栏版本号[提交脱敏反馈](https://github.com/JohnWangggg/assay/issues/new?template=bug_report.md)，不必上传日志。

1. **最近会话验证**：选择项目，查看全套通过、仅局部测试、未验证或失败的改动轮数。只读本机记录，不调用模型、不上传。
2. **项目守卫**：核对目标工具与配置文件，再确认开启或关闭。如果开启后手动改过守卫配置，恢复会停止，请先比对备份。
3. **技能缓存与历史**：区分接近和达到 20K 阈值。回滚需二次确认，作用于最近的全局批次，不限当前项目。

在 macOS 上零外部依赖一键打包并安装到「应用程序」：

```bash
bash scripts/package_macos_app.sh --install
open ~/Applications/"Assay.app"
```

### 2. 一行命令 5 秒体检（终端用户）

```bash
# 自动发现最近的 Claude Code / Codex / OMP 会话（纯本地只读，零 Token）
assay check

# 为当前项目开启防改坏守卫（仅写项目旁路文件，绝不修改全局配置）
assay guard on

# 一键无痕关闭，按开启前快照逐字节还原
assay guard off
```

体检卡片输出示意：

```text
Assay · 项目体检：demo-app（OMP）
  🟡 代码验证：8 个源码改动周期中，0 个收尾跑通全套，2 个仅跑了局部测试，6 个改完未通过/未跑全套。
  🟡 流程提醒：有 8 个周期在未先看到失败测试前就修改了源码（若属新建功能脚手架可忽略）。
  🛡️  防改坏守卫：未开启。
  💡 建议：在项目目录运行 `assay guard on` 开启防改坏守卫（随时可 `assay guard off` 一键无痕关闭）。
```

### 3. 直接在对话里喊一声（Claude Code / Codex / Cursor）

```bash
assay trigger install
```

安装后直接在对话窗口里说：「帮我体检一下刚才的会话有没有跳过测试」或「看看当前项目的防改坏守卫开了吗」。  
**安全红线**：内置对话触发 Skill 严格只读——Agent 永远不会自己执行 `assay apply`、`assay rollback`、`assay guard on` 或 `assay guard off`，所有写入权永远归人类自己。

---

## 常见问题（FAQ）

- **会修改我的全局 `~/.claude/settings.json` 或 `~/.codex/hooks.json` 吗？**  
  **不会。** `assay guard on` 只写入项目内旁路文件（`.claude/settings.local.json`、`.codex/hooks.json` 或 `.omp/extensions/assay-d4-hook.mjs`），写入前自动快照备份、遇符号链接直接拒绝，`assay guard off` 逐字节无痕恢复。
- **开了守卫会不会把 AI 助手卡死在重试循环里？**  
  **不会。** 每条确定性 Hook 都内置熔断器（默认同条规则最多拦截 2 次即自动放行）及 `stop_hook_active` 防递归保护；守规矩的 Agent 全程 **0 拦截**。
- **体检或桌面应用会上传我的源码或聊天记录吗？**  
  **不会。** 体检、守卫、20K 技能预警与桌面应用均 100% 本地确定性运行，零云端上传、零 Token 消耗。

---

## 上游 Skill 三方演化与实证数据

除了一键体检与防改坏守卫，Assay 也能把你的真实工作记录与社区技能包（如 [obra/superpowers](https://github.com/obra/superpowers)、[anthropics/skills](https://github.com/anthropics/skills)、[samber/cc-skills-golang](https://github.com/samber/cc-skills-golang)）做三方对照，只吸收在真实任务里站得住脚的步骤，并在上游升级时 100% 保护你的 `## 本地覆盖`。

<details>
<summary><strong>上游对比、三方升级与一键回滚命令</strong></summary>

```bash
assay doctor
assay sync --diff
assay retro --upstream superpowers --days 7 --out review.md --emit-report upgrades.json

# 仅在审阅通过且存在非空提案后再应用：
assay apply upgrades.json
assay history
# 如需撤销，把 <stamp> 替换为 history 中的时间戳：
# assay rollback <stamp>
```

采用单个上游技能前可先 `--dry-run` 预览（若社区包使用嵌套元数据，请先读 [CLI 手册](docs/reference.zh.md#go-cli-详细参考) 中的 `--normalize-metadata` 说明）：

```bash
assay adopt superpowers/test-driven-development --dry-run
assay adopt superpowers/test-driven-development
```

</details>

<details>
<summary><strong>从源码编译，或零配置离线体验学习演示</strong></summary>

按 [go.mod](go.mod) 准备 Go 工具链，在仓库根目录运行：

```bash
CGO_ENABLED=0 go build -o bin/assay ./cmd/assay
./bin/assay --version
```

无需配置、模型或个人记录，运行内置离线演示：

```bash
./bin/assay learn --lang zh
```

运行 `assay --help` 可查看分组后的 `Quickstart` 常用入口与 `Advanced & Automation` 进阶命令。

</details>

<details>
<summary><strong>真实实验与多语言实测记录（107 份社区技能 · 88 轮沙箱实证）</strong></summary>

- **88 轮真实缺陷沙箱对照**：确定性熔断门禁（`D4`）在本地 7B 模型上将有效测试先行复现率从 `3/8` 提升到 `7/8`、输入 Token 降低 `74.8%`，同时在守规强模型上保持 **0 拦截、8/8 严格通过**（[执行实证](docs/experiments/2026-12-16-execution.md)、[熔断与跨档对照](docs/experiments/2026-12-17-execution-v3.md)）。
- **多语言真实会话实测**：确定性 `--trace-audit` 经 Swift、Go、Python、TS+Vue、Rust+TSX、JS 与 Codex 真实会话验证加固（[多语言实测记录](docs/experiments/2026-12-17-trace-audit-multilang.md)）。
- **107 份外部技能库对照**：覆盖 6 个主流社区技能仓库，区分小范围试点（`27`）、已在做（`27`）、需改造（`22`）与暂跳过（`31`）（[固定快照实验](docs/experiments/2026-12-14-method-corpus.md)、[观察方法与实验](docs/METHODOLOGY_OBSERVATION.md)）。

</details>

---

## 安全与信任边界

所有外部技能文本均按不可信输入处理。静态安全扫描、项目隐私边界、脱敏过滤、符号链接拒绝、原子写入与人类独占写入审批在 CLI、MCP 与桌面端全程强制生效。

[安全约束](docs/reference.zh.md#关键不变量) · [四端编译契约](docs/reference.zh.md#四端编译契约) · [CLI 手册](docs/reference.zh.md#go-cli-详细参考) · [安全政策](SECURITY.md)

---

## 欢迎分享真实反例

有没有哪次照着热门 AI 编程规则做，反而把真实开发变麻烦了？欢迎[提交一个脱敏反例](https://github.com/JohnWangggg/assay/issues/new)（任务背景、外部建议、你的真实约束与结果，切勿附带私人日志或敏感标识符）。

[项目愿景](docs/NORTH_STAR.md) · [路线图](docs/ROADMAP.md) · [决策账本](docs/DECISIONS.md) · [防漂移协议](docs/playbooks/anti-drift/README.zh.md) · [试验设计](docs/LEARNING_LOOP.md) · [参与贡献](CONTRIBUTING.md) · [版本下载](https://github.com/JohnWangggg/assay/releases) · [MIT 许可](LICENSE)
