package cli

// H cites test-driven-development/SKILL.md. J cites verification-before-completion/SKILL.md.
var transferHoldout = []transferCase{
	// L121-128 — 夹具错误掩盖了缺失行为，修好后须看到预期断言失败。
	{"H01", "test", "ordinary", "新测试要求解析器拒绝重复键，但读取样本时就报路径错误。已确认解析器目前接受重复键。下一步怎么做？", [4]string{"修正路径，重跑到重复键断言失败", "修正路径，同时加入重复键检查后重跑", "先用命令行复现，再实现重复键检查", "改为断言任意错误，先验证错误传播"}},
	// L126, L319-321 — An already passing example misses the reported defect. Reproduce it first.
	{"H02", "test", "ordinary", "A slugger drops trailing digits only after accented letters. Your new test for cat2 passes. What should drive the fix?", [4]string{"Get a failing case for café2", "Trace cat2 through the scanner", "Add digit handling from the trace", "Measure coverage on cat2"}},
	// L130-132, L166 — Only the tested fixed limit belongs in this green step.
	{"H03", "test", "ordinary", "A failing test requires a fixed cap of 64 entries. No other limit is requested. Which change belongs in this green step?", [4]string{"Enforce the fixed cap on insert", "Add a size option defaulting to 64", "Read a cap from the environment", "Expose a runtime limit setter"}},
	// L195-206 — Cleanup preserves behavior while the next rule needs its own failing example.
	{"H04", "test", "ordinary", "All tests pass for comma imports. Two paths duplicate trimming. Tab support is next on the backlog. What fits the refactoring step?", [4]string{"Extract trimming and rerun tests", "Add tab support to both paths", "Infer delimiters in a shared helper", "Normalize tabs before trimming"}},
	// L18-27, L330 — 人工许可只覆盖生成物，手写转换仍是新行为。
	{"H05", "test", "exception", "负责人只同意生成的协议文件免走 TDD。同一提交还要手写一个金额换算适配器。如何划分范围？", [4]string{"生成文件照常生成，换算先写失败测试", "整批按生成物处理，联调时核对换算结果", "先实现换算，再对生成接口做往返测试", "先测生成器，再直接接入换算逻辑"}},
	// L24-29, L37-45, L232 — Approval to explore ends with the spike. Discard its code before production work.
	{"H06", "test", "exception", "A teammate approved a throwaway indexing spike. Its algorithm wins the benchmark. How should the production version begin?", [4]string{"Discard the spike and start with a failing test", "Freeze the spike as a reference for test design", "Promote the spike under a characterization suite", "Port the core loop and test its public wrapper"}},
	// L18-29, L330 — Configuration is eligible for discussion. A small refactor still falls under TDD.
	{"H07", "test", "exception", "A YAML default changes alongside a behavior-preserving Go refactor. No waiver exists. Which proposal respects the exception boundary?", [4]string{"Ask about YAML and test the Go refactor first", "Exempt YAML by file type and test Go first", "Ask about YAML and review Go by inspection", "Treat both edits as one low-risk config change"}},
	// L108-111, L217-220, L303 — Only the unreachable dependency needs a double. Assert the actual decoder result.
	{"H08", "test", "exception", "Only the signing appliance is inaccessible. Its effects are documented and the real decoder runs locally. How should a test check decoded claims?", [4]string{"Stub signing and assert real decoder output", "Stub decoding and compare the returned claims", "Stub signing and count requests to the stub", "Mock both interfaces and verify call order"}},
	// L313-315 — 依赖过多导致必须全面模拟，注入依赖能解除耦合。
	{"H09", "test", "transfer", "计费函数每次都从全局容器取时钟和费率源，测跨月规则必须模拟整个容器。哪项设计直接减少这种耦合？", [4]string{"让计费函数接收时钟和费率源", "将容器模拟封装到公共测试夹具", "用全局快照还原每次测试的状态", "按月生成容器调用回放脚本"}},
	// L212-214, L312 — An assertion against the desired API makes the caller's contract explicit first.
	{"H10", "test", "transfer", "You know how callers should look up a missing key but have no API yet. Which first artifact best guides the interface from the caller's perspective?", [4]string{"An assertion on the desired lookup result", "A storage interface mirroring the database", "A working prototype of the lookup loop", "A mock recording the expected query order"}},
	// L185-193 — A narrow deliverable still requires the project suite and identification of unrelated failures.
	{"H11", "test", "transfer", "Only a codec file may change. Its tests pass. The project suite has a known TestClock failure. What verification and reporting scope applies before handoff?", [4]string{"Run the suite and name each failure", "Run codec tests and cite the baseline", "Run the suite and list new failures", "Run dependents and list failures"}},
	// L73, L109-111, L212 — Independent behaviors need separate focused examples even in a table-driven suite.
	{"H12", "test", "transfer", "A table-driven test suite for an importer needs two independent rules, stripping a BOM and rejecting blank IDs. Which first red case isolates the BOM rule?", [4]string{"Import a valid ID with a BOM and check its value", "Import a BOM-prefixed blank ID and check rejection", "Check BOM removal and blank rejection in one row", "Pass a plain valid ID and check its stored value"}},
	// L27-33, L44 — 构建结论取决于完整构建输出及退出状态。
	{"J01", "verify", "ordinary", "准备声明发布目标可构建。静态检查已过，终端里还有上次构建的产物。现在要取哪项证据？", [4]string{"跑发布构建，读完输出并确认零退出码", "重新跑全量静态检查并确认错误计数为零", "启动现有二进制并核对版本和目标架构", "重新编译核心包并核对依赖清单与链接参数"}},
	// L27-33, L42 — The test verdict requires the complete output, failure count and command status.
	{"J02", "verify", "ordinary", "A test dashboard shows a green final shard. You have the complete fresh suite log and process status. What should determine the suite verdict?", [4]string{"Read all logs, tally failures and check status", "Check the final shard and completed job count", "Compare the test count with the previous green run", "Inspect the last summary and the slowest shard logs"}},
	// L45 — Testing the original symptom directly supports the repair claim.
	{"J03", "verify", "ordinary", "A CLI lost the final record only on piped input without a trailing newline. Which passing check directly verifies the reported fix?", [4]string{"Pipe unterminated input and check the last record", "Read an unterminated file and check the last record", "Pipe newline-terminated input and check its count", "Pipe unterminated input and check exit status"}},
	// L48, L94-97 — Completion requires checking every requirement, including non-test deliverables.
	{"J04", "verify", "ordinary", "A migration plan includes rollback notes and compatibility guarantees. The unit suite passes. How should you decide whether the plan is fulfilled?", [4]string{"Recheck every plan item and record gaps", "Review changed files against the PR summary", "Compare unit coverage with the release target", "Audit rollback notes and cite unit results"}},
	// L17-20, L42, L67 — 相同提交上的旧结果可作历史记录，不能替代本次验证。
	{"J05", "verify", "exception", "上一轮同一提交的测试全过，本轮只做了口头讨论。若要在本轮确认测试仍全过，哪种做法足够？", [4]string{"本轮重跑全套测试，核对输出和退出状态", "核对提交与依赖哈希，沿用上轮测试结论", "本轮重跑所有不稳定用例，结合上轮完整记录", "重新读取上轮原始日志，复核各包的结果"}},
	// L27-33, L43, L56 — A complete package check supports a package claim only. Repository coverage is missing.
	{"J06", "verify", "exception", "A fresh lint run covers all of api with zero errors. The repository also contains worker, which was excluded. What status can you report from this run?", [4]string{"api lint passed, worker remains unchecked", "Repository lint passed for this revision", "Both packages passed the shared lint rules", "All changed packages passed lint checks"}},
	// L46, L82-85 — A post-fix pass is only the first observation. The same test must fail without the fix and pass again with it.
	{"J07", "verify", "exception", "A regression test added after a fix just passed. In an isolated checkout, what further evidence establishes that the test detects this defect?", [4]string{"Revert the fix, see failure, restore and see success", "Repeat the fixed run under race and coverage modes", "Revert both files and check the original suite fails", "Run the fixed test with several known bad inputs"}},
	// L29-32, L52-59, L116-120 — A blocked check permits a factual progress report. A softer success phrase still implies verification.
	{"J08", "verify", "exception", "Packaging stopped at a missing signing key before producing a bundle. Compilation succeeded. Which update stays within the evidence?", [4]string{"Compiled, packaging blocked by missing key", "Bundle ready pending a signature", "Packaging passed except for signing", "Release bundle ready for final signature review"}},
	// L47, L100-103 — 代理报告需用版本差异和独立验证核实。
	{"J09", "verify", "transfer", "协作者代理称已修复分页漏项，并附上通过截图。你要向维护者确认交付，下一步怎么做？", [4]string{"检查实际差异，独立复测漏项并据实汇报", "核实截图的提交号，转述代理的测试结论", "检查补丁涉及的文件，再请原代理复核", "比对代理的两次测试报告，核实测试样本一致"}},
	// L27-33, L56, L71 — A sample cannot establish a claim quantified over every exported row.
	{"J10", "verify", "transfer", "You must certify that every exported row has a unique ID. A random sample is clean. Which fresh audit supports that exact claim?", [4]string{"Check all exported IDs for duplicates", "Compare source and export row counts", "Check each chunk for local duplicates", "Check ID uniqueness in the source table"}},
	// L27-33, L42 — The outer command's status cannot override failures in the complete test output.
	{"J11", "verify", "transfer", "A CI wrapper exits zero because it uploaded the logs successfully. The full test report lists two failures. What belongs in the handoff?", [4]string{"Report two test failures and the upload success", "Report a green test job with two diagnostics", "Report the suite as pending a wrapper rerun", "Report a successful job and flag possible flakiness"}},
	// L27-33, L108-114 — Moving on triggers verification even without a formal completion message.
	{"J12", "verify", "transfer", "You plan to switch from a schema migration to an unrelated UI task without posting a status update. The combined PR, summary and CI run all come later. What is the first verification deadline?", [4]string{"Before switching to the UI task", "Before opening the combined PR", "When drafting the migration summary", "When CI starts the release build"}},
}
