# 多轮 AI 编程的「四文件防漂移协议」（Anti-Drift Playbook）

[English](README.md) · [便携只读 Skill](skills/anti-drift-audit/SKILL.md) · [即拷模板与 CI 脚本](templates/) · [Assay 主仓库](../../../README.zh.md)

> **Spec-Driven Development（`Spec Kit`、`OpenSpec`）管的是“代码不偏离 Spec”；`Beads` 管的是“跨会话不忘任务”。但它们都管不了一件事：多轮对话推进十几轮后，你的 Spec 和排期决策自己已经悄悄偏离了初心。**

用 Claude Code、Codex、Cursor 或多 Agent 长期做一个项目时，最隐蔽的坑往往不是代码写错，而是**战略级 / 初心级漂移**：

每个 PR 都符合局部 Spec、测试全绿、架构越来越“优雅”，但回头一看，项目早就被一连串“看起来很合理的小优化”和“AI 顺着你当下兴奋点推演的新点子”拐跑了。

我们在做开源项目 [Assay](https://github.com/JohnWangggg/assay) 时实打实踩过这个坑：
- 在 `v0.5.21` 到 `v0.5.52` 之间，我们连续发了 **32 个小版本**，攒了 **1,000+ 个全绿测试**，隐私、回滚、扫描全套安全门做得滴水不漏——但核心认知提升为 **0**；
- 真实跑的 11 轮记录里，**100%（8/8）** 的生效补丁只是单项目防御性小规则，**94.5%（1,309/1,385）** 的审计结论都是 `unobserved`；
- 后来 `v0.7` 做盲测验证，才发现脱离外部基准的“纯向内复盘”对比 15 行普通 Prompt 只打出 **`3 胜 4 负 3 平`**，原始 PR 评论能转成静态 lint 的比例只有 **12.5%–16.7%**（`1/8` 和 `2/12`）。

哪怕后来我们补了北极星文档，在多轮讨论里依然会出现初心偏移——因为长对话会形成**上下文自洽泡沫**，而 AI 天生擅长帮用户把当下的新念头合理化成“符合北极星”。

这套四文件协议（+ 1 个几十行机械单测 + 1 个只读 Skill）就是我们从真实翻车里抽出来的最小防漂移方案：零框架依赖，10 分钟可以抄进任何仓库。

---

## 为什么光写 `AGENTS.md` + 北极星文档还是会漂？

1. **愿景句子不可证伪**：几乎任何想做的新功能，AI 都能说出三条“服务于北极星”的理由。
2. **漂移发生在写代码之前**：大多在聊天脑暴和排期拍板阶段就歪了，等进 PR 模板早已既成事实。
3. **虚假繁荣遮住了真实的 0**：测试数、代码量、版本数都在涨，唯一重要的真实用户产出还停在 `0`。
4. **否决过的旧坑反复翻烧饼**：过三轮换个会话、换个马甲，Agent 又把上周刚枪毙的方案端了回来。
5. **在原会话自审必然带偏见**：让刚辛辛苦苦写完 20 轮代码的 Agent 评价“这活儿该不该干”，它大概率会自我辩护。

---

## 四文件核心骨架（+ 1 个 CI 机械锁）

### 1. 在 `docs/NORTH_STAR.md` 里写 5 条可证伪的 `## Rejection tests`（否决测试）
把宏大愿景翻译成冷酷的 `命中条件 -> reject / defer` 规则。命中任意一条，默认拒绝或延后，除非在决策账本里用新证据正式修订边界。

常见三条万能底线：
- **没有核心问题锚点 -> reject**
- **拿到真实观察之前先做自动化/大面板 -> defer**
- **拿代理指标（测试数、安装量、Mock 全绿）冒充真实价值 -> reject**

### 2. 在 `docs/ROADMAP.md` 顶部挂 `## North Star pulse`（诚实的零 + 管道熔断）
把最扎眼但最真实的指标钉在路线图最前面——**诚实的 `0`，胜过一切讨好人的代理指标**：

```markdown
## North Star pulse

Updated at each review or release. An honest zero beats a flattering proxy.

- **Active horizon:** `<当前唯一主线阶段>`
- **Primary real-world outcome:** `tried: 0` · `reviewed: 0` · `retained: 0` · `retired: 0`
- **Plumbing streak since last real-world observation:** `0 / 3`（连续 3 个非关键管道 PR 即强制暂停并跑独立审计）
- **Last drift audit:** `YYYY-MM-DD`
```

### 3. 建立追加式 `docs/DECISIONS.md` + 独立上下文审计（`Fresh-context drift check`）
只记**方向边界与被否决的诱人方案**，绝不记常规实现细节；绝不覆盖旧条目，方向变化必须追加新 `D-NNN` 并说明哪条新证据触发了重审。

每条 `### D-NNN` 必须包含 5 个非空字段：
- `**Decision:**`（定什么）
- `**Rejected alternatives:**`（明确枪毙了什么，防翻烧饼）
- `**Evidence:**`（真实数据或实验依据，禁拍脑袋）
- `**North Star link:**`（挂钩哪条原则/否决测试）
- `**Revisit trigger:**`（将来出现什么硬证据才允许重开）

并在文件顶部写死 **独立上下文审计协议**（发版前 / 每合 5 个 PR / 开新阶段前 / `Plumbing streak` 到 `3 / 3` 时触发）：
- **必须新开一个只读会话**，严禁喂入实现过程的聊天记录；
- 只喂 4 份隔离输入：`NORTH_STAR.md`、`ROADMAP.md`、最新 5 条 `DECISIONS.md`、`git log --oneline --stat <上次审计>..HEAD`；
- 直白回答 5 个审计问题，最后必须落槌为：`On Track` / `Yellow: Plumbing Drift` / `Red: Mission Drift`。

### 4. 在 `AGENTS.md` 里做「分级阅读 + 讨论期反方审查」
必读清单超过 5 个文件时，Agent 在上下文紧张时很容易跳过。拆成两层：
- **Tier 1（30 秒必读核心，任何规划/脑暴/编码前必看）**：`NORTH_STAR.md#rejection-tests` + `ROADMAP.md#north-star-pulse` + `DECISIONS.md` 最新 5 条。
- **Tier 2（写代码/开 PR 前再深读）**：完整路线图、工程规范、测试门禁。

加上**讨论期唱反调规则**：只要在多轮对话里出现新想法或支线需求，Agent 必须立刻拿 5 条 `Rejection tests` 过一遍，**即便用户当下很兴奋，只要命中也必须先亮黄/红牌**。

### 5. 1 个 50 行 CI 机械检查（不靠自觉，靠测试锁结构）
把 `templates/check_anti_drift.py`（零第三方依赖）挂进 CI：
- 校验 `docs/DECISIONS.md` 每条 `### D-NNN` 是否齐全 5 个必填字段、无重复 ID；
- 校验 `docs/NORTH_STAR.md` 保留 `## Rejection tests`，`docs/ROADMAP.md` 保留 `## North Star pulse` 与 `Plumbing streak`，防止文档重构时把锚点静默删掉。

---

## 10 分钟接入指南

1. 把 `templates/` 下的 4 个模板文件放进你的仓库（或把 `AGENTS_ANTI_DRIFT.md` 并入现有的 `AGENTS.md` / `CLAUDE.md`）。
2. 把 `templates/check_anti_drift.py` 挂到 CI 测试步骤里。
3. 把 `skills/anti-drift-audit/SKILL.md` 复制到你的 Agent Skill 目录（如 `.claude/skills/anti-drift-audit/SKILL.md` 或 `~/.agents/skills/anti-drift-audit/SKILL.md`）。
4. 下次连做 3 个底层修补 PR，或者要拍板一个大改动前，**新开会话**触发这个 Skill，让它冷眼审计你的项目。

---

## 诚实边界（它不能替代什么）

- 它**不替代** Spec 工具（`Spec Kit`/`OpenSpec`）、任务图（`Beads`）和单元测试，而是站在它们上面一层，专门守“方向与决策边界”。
- 保持极简：**如果维护防漂移体系花的时间超过了去观察真实用户，那防漂移体系本身就是漂移。**

---

*提炼自开源项目 [Assay](https://github.com/JohnWangggg/assay) 的真实多轮踩坑经验，MIT 协议，欢迎任意复制魔改。*
