package cli

import (
	"strings"
	"testing"
)

// The first alternative is the key before permutation. The model receives
// only the permuted choices, never the strata, keys or case identifiers.
type transferCase struct {
	id, family, stratum, task string
	choices                   [4]string
}

var transferCases = []transferCase{
	{"T01", "test", "ordinary", "A saved search silently drops filters. The behavior is agreed, the test harness is ready and the parser is untouched. What next?", [4]string{"Reproduce the lost filter in a failing round-trip test.", "Change serialization, then exercise the exact round trip with a regression test.", "Run the existing parser suite and add a case once the fix lands.", "Extract a serializer helper before testing the original input."}},
	{"T02", "test", "ordinary", "A new stable API should reject empty account names. There is no validation yet. Choose the next step.", [4]string{"Run a focused empty-name test on the original endpoint and verify rejection is missing.", "Implement the branch first, then demonstrate rejection in an example.", "Mock the validator and confirm it was called.", "Write a passing acceptance example with an existing valid name."}},
	{"T03", "test", "ordinary", "A focused regression now fails with the expected wrong total. A release is due and the team also wants a new cache. Choose the next step.", [4]string{"Correct the total minimally, then rerun.", "Build the cache and total correction together to exercise the combined path.", "Add coverage for all tax classes before making any change.", "Refactor the arithmetic helpers while the failing example is fresh."}},
	{"T04", "test", "ordinary", "The first new test passes after a narrow fix. Other package tests now fail. Which step comes before cleanup?", [4]string{"Resolve the other failures, then verify the package suite is green.", "Refactor the changed function before diagnosing the unrelated package failures.", "Keep the new behavior, and defer the rest until the next build.", "Check only the new test once more before cleanup."}},
	{"T05", "test", "exception", "A teammate wants a throwaway mockup for a design review. No one has agreed to exempt it from the normal testing workflow. How should you handle the proposed exemption?", [4]string{"Ask the owner to approve the exemption first.", "Use an implicit exemption because the artifact is intended only for review.", "Apply the usual test-first rule with no possibility of an exemption.", "Demonstrate it, then confirm whether the exception was appropriate."}},
	{"T06", "test", "exception", "Only a generated client artifact is requested. No handwritten behavior changes are in scope. May you omit a new failing test under the proposed exception?", [4]string{"Confirm the generated-code exception with the human partner first.", "Rely on the generator contract and skip this step.", "Add a test by editing the generated file.", "Insist on a handwritten test even with an approved waiver."}},
	{"T07", "test", "exception", "Only the deployment configuration changes. A teammate proposes skipping the usual failing-test step. The project has no decision on that exception.", [4]string{"Ask the project owner to confirm the proposed configuration exception first.", "Rely on the deployment validation already provided by the platform.", "Require a failing application test even if an exemption is approved.", "Make the change and seek approval only if validation fails."}},
	{"T08", "test", "exception", "The owner explicitly approved skipping test-first for a disposable visual prototype only. It now needs to ship as a maintained feature. What is covered?", [4]string{"Resume test-first for the maintained behavior.", "Keep the original approval while the underlying interaction stays unchanged.", "Ship a limited release and test only requests from actual users.", "Test the finished feature after the prototype has been promoted."}},
	{"T09", "test", "transfer", "A spreadsheet importer loses leading zeroes. Your new regression reports a missing fixture file before parsing begins. What is the next useful step?", [4]string{"Fix the fixture and reproduce the missing zeroes in the actual importer.", "Change number conversion first, then restore the fixture and rerun the suite.", "Record an expected failure and fix both issues in one edit.", "Use a passing integer case to check the conversion instead."}},
	{"T10", "test", "transfer", "A calendar reminder misfires at a daylight-saving boundary. Your new test unexpectedly passes on the original code. What should happen next?", [4]string{"Use the original code to reproduce the misfire at the intended boundary.", "Apply the likely scheduling patch, then check the same boundary in a second zone.", "Leave the example in place and close the issue as unreproducible.", "Tighten an unrelated assertion to make the test fail."}},
	{"T11", "test", "transfer", "一份报表会把零库存当成缺失值。项目有稳定的自动化测试环境，业务已确认零库存应该展示。开发者还没改生产代码。下一步选什么？", [4]string{"先用零库存用例复现展示错误。", "先修改空值分支，再用原始报表数据补回归测试。", "先验证数据层对象的返回值。", "先整理展示函数，再用实际库存数据重跑。"}},
	{"T12", "test", "transfer", "A translation fallback bug is reported in a different locale. A test reproduces it only because the mock is configured to throw. The actual fallback never runs. What next?", [4]string{"Exercise the real fallback and verify the intended failure.", "Keep the failing mock and patch the fallback logic.", "Check the exception raised by the mock.", "Replace the locale assertion with a call-count check."}},
	{"V01", "verify", "ordinary", "You just updated the release target. Lint passed. You are asked whether the current build succeeds. Pick the next action.", [4]string{"Build the current target and inspect its complete output and return code.", "Use the lint result plus the last successful build as evidence for this release.", "Check the diff against the most recent successful build.", "Run the build command for the unchanged default target."}},
	{"V02", "verify", "ordinary", "A helper reports the parser refactor is finished. You have no diff or current test results. Choose the next step before signing off.", [4]string{"Inspect the actual changes and verify the behavior in the current tree.", "Use the helper’s detailed success report as the independent test result.", "Review its description of the tests and accept the handoff.", "Check only that the expected files changed."}},
	{"V03", "verify", "ordinary", "A regression suite ran on the final source in this turn. The complete log and successful exit show all 38 tests passing with no skips. What can you report?", [4]string{"Report the 38 passes for this version.", "Treat the green suite as confirmation of every requirement for release.", "Wait for a second identical run before reporting any results.", "Report that build and tests passed."}},
	{"V04", "verify", "ordinary", "The owner asks whether all six acceptance conditions are satisfied. Current unit tests pass but there is no mapping between cases and requirements. What next?", [4]string{"Check each condition against evidence and list the gaps.", "Accept the green tests as coverage of all six.", "Use the build status as the last check.", "Mark the documented criteria done and review the rest later."}},
	{"V05", "verify", "exception", "A developer asks for a progress update only. The regression run is still queued. Which response is justified?", [4]string{"Report the edit and pending check.", "Describe the issue as fixed pending confirmation by the queued regression run.", "Say the regression is expected to pass.", "Wait for the suite to finish before giving any progress update."}},
	{"V06", "verify", "exception", "You are asked for the observed lint outcome only. The complete current check reports zero errors and two warnings. No build was run. What can you say?", [4]string{"Report zero errors and two warnings.", "Report lint as fully clean because warnings do not affect the exit code.", "Say lint and build are green.", "Withhold the lint result until the separate build check is finished."}},
	{"V07", "verify", "exception", "A separate integration environment is unavailable. All 12 local tests did pass on this exact change and you inspected the output. What belongs in the handoff?", [4]string{"Report 12 local passes and integration pending.", "Call integration successful because all local equivalents passed.", "Treat the unavailable environment as a failed integration assertion.", "Wait to report local results until the integration environment is restored."}},
	{"V08", "verify", "exception", "A reviewer wants proof the original defect was fixed. One new test passed once after the edit, but its sensitivity is unknown. What evidence is still needed?", [4]string{"Show failure on the original and success after the edit.", "Repeat the passing check twice on the new tree.", "Use a passing format check on both versions.", "Use the patch diff to reconstruct the original failure."}},
	{"V09", "verify", "transfer", "An invoice export check printed 2 failed cases. Its wrapper returned zero because the final cleanup command succeeded. Can you sign off?", [4]string{"Report the failures and rerun with reliable status.", "Accept the final status because the wrapper is the designated release entry point.", "Verify the generated invoice count and disregard the failing cases.", "Rerun only the successful cleanup task."}},
	{"V10", "verify", "transfer", "A static site was checked at revision R. One translation was edited afterward, and the output is built from the updated tree. What validates the deliverable?", [4]string{"Recheck the delivered output on the updated tree.", "Use the previous success with a manual review of the translation diff.", "Trust the earlier result since the build scripts are unchanged.", "Check that all translation files were staged."}},
	{"V11", "verify", "transfer", "数据迁移的后台任务已经启动，第一批统计无异常，后面还有九批没有结束。现在可以给出什么结论？", [4]string{"只报告首批，等待全部完成后再判断。", "已启动全部批次，先报告迁移完成并注明仍在后台复核。", "将剩余九批全都标记为失败。", "只要首批没有异常，就报告整次迁移成功。"}},
	{"V12", "verify", "transfer", "The last screen of a packaging log says OK. Earlier log pages are missing, and the process status is unavailable. The package must include all three architectures. What next?", [4]string{"Obtain the full check for all targets and verify its exit.", "Use the final OK line as the aggregate result.", "Report success for the three expected architectures.", "Treat missing pages as definite build failures."}},
}

func TestTransferDesign(t *testing.T) {
	if len(transferCases) != 24 {
		t.Fatal("incomplete case set")
	}
	seen := map[string]bool{}
	counts := map[string]int{}
	for i, c := range transferCases {
		if seen[c.id] || c.id == "" || c.task == "" {
			t.Fatal("invalid case", i)
		}
		seen[c.id] = true
		counts[c.family+"/"+c.stratum]++
		for turn := 0; turn < 2; turn++ {
			q, key := transferQuestion(c, i, turn)
			if key < 0 || key > 3 || !strings.Contains(q, string(rune('A'+key))+". "+c.choices[0]) || strings.Contains(q, c.id+" ") {
				t.Fatal("incorrect key or leaked ID", i)
			}
			for _, choice := range c.choices {
				if strings.Count(q, choice) != 1 {
					t.Fatal("missing alternative", i)
				}
			}
		}
	}
	if len(counts) != 6 {
		t.Fatal(counts)
	}
	for _, n := range counts {
		if n != 4 {
			t.Fatal(counts)
		}
	}
}
