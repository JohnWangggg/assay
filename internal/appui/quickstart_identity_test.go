package appui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestQuickstartStableLabels(t *testing.T) {
	long := strings.Repeat("界", 20)
	for _, tc := range []struct{ left, right, name, other, hint string }{
		{"/work/east/demo", "/work/west/demo", "demo", "demo", "east"},
		{"/work/east/" + long + "A", "/work/west/" + long + "B", long + "A", long + "B", "east"},
		{"/east/shared/demo", "/west/shared/demo", "demo", "demo", "#"},
		{"/Users/personA/demo", "/home/personB/demo", "demo", "demo", "#"},
		{`C:\Users\personA\demo`, `C:\Users\personB\demo`, "demo", "demo", "#"},
	} {
		p := []QuickstartProject{{Path: tc.left, Name: tc.name, Source: "Codex"}, {Path: tc.right, Name: tc.other, Source: "Codex"}}
		labels := projectLabels(p)
		slices.Reverse(p)
		reverse := projectLabels(p)
		if labels[0] == labels[1] || labels[0] != reverse[1] || labels[1] != reverse[0] || !strings.Contains(labels[0], tc.hint) || strings.ContainsAny(strings.Join(labels, ""), `/\`) || strings.Contains(strings.Join(labels, ""), "person") {
			t.Errorf("ambiguous or unsafe: %q -> %q", labels, reverse)
		}
	}
	var group []QuickstartProject
	for _, name := range []string{"longnameA", "longnameB"} {
		for _, parent := range []string{"east", "west"} {
			group = append(group, QuickstartProject{Name: name, Path: "/work/" + parent + "/" + name})
		}
	}
	if labels := projectLabels(group); labels[0] == labels[2] {
		t.Errorf("secondary truncation merged projects: %q", labels)
	}
	if got := projectLabels([]QuickstartProject{{Path: "/work/east/demo", Name: "demo"}})[0]; got != "demo" {
		t.Errorf("unique label %q", got)
	}
}

func TestQuickstartMissingEvidence(t *testing.T) {
	a := quickTestApp(t)
	if got, _ := a.verification(QuickstartCheckResult{Status: "ok", Unknowns: 2, Severity: "muted", Headline: "no edits"}); got != "记录不完整，无法判断验证情况" {
		t.Errorf("unknown records: %q", got)
	}
	a.qs.checkResult = QuickstartCheckResult{Status: "no_sessions"}
	if got := a.qs.source(); got != "" {
		t.Errorf("missing session attributed to %q", got)
	}
}

func TestQuickstartReorderedConsentBounds(t *testing.T) {
	for _, size := range [][2]int{{900, 650}, {1080, 740}} {
		for skin := 0; skin < 3; skin++ {
			for _, zh := range []bool{true, false} {
				t.Run(fmt.Sprint(size, skin, zh), func(t *testing.T) {
					tr := (&app{zh: zh}).tr
					name := strings.Repeat("界", 20)
					projects := []QuickstartProject{{Name: name, Path: "/work/east/" + name, Source: "Claude Code"}, {Name: name, Path: "/work/west/" + name, Source: "Claude Code"}}
					j := startQuickJourneyAt(t, projects, "20261217T090000Z", size[0], size[1], skin, zh, "1 / 2")
					check, status := "check:"+projects[0].Path, "status:"+projects[0].Path
					j.expect(check, status)
					label := projectLabels(projects)[0]
					slices.Reverse(projects)
					j.click(tr("刷新", "Refresh"), check, status)
					j.visible(label)
					bounds := func(label string) {
						t.Helper()
						r := j.buttonBounds(label)
						if r.X < 0 || r.Y < 0 || r.X+r.W > float32(size[0]) || r.Y+r.H > float32(size[1]) {
							t.Errorf("%q outside: %+v", label, r)
						}
					}
					for _, pair := range [][2]string{{tr("开启守卫", "Enable guard"), tr("确认开启", "Confirm enable")}, {tr("回滚此批次", "Roll back batch"), tr("确认回滚", "Confirm rollback")}} {
						bounds(pair[0])
						j.click(pair[0])
						bounds(pair[1])
						bounds(tr("取消", "Cancel"))
						j.click(tr("取消", "Cancel"))
					}
					j.click(tr("开启守卫", "Enable guard"))
					identity := strings.Split(label, "   ·   ")[0]
					j.visible(tr("写入目标：", "Write to: ") + "Codex · " + identity)
					j.click("OMP")
					j.click(tr("开启守卫", "Enable guard"))
					j.click(tr("确认开启", "Confirm enable"), "guard:"+projects[1].Path+":omp:true")
					bounds(tr("关闭守卫", "Disable guard"))
					j.click(tr("关闭守卫", "Disable guard"))
					j.visible(tr("写入目标：", "Write to: ") + "OMP · " + identity)
					bounds(tr("确认关闭", "Confirm disable"))
					bounds(tr("取消", "Cancel"))

					// Three hosts, a source mismatch, a cache warning and recent edits.
					a := buildFixtureAppForRender(t, "quickstart", skin)
					a.zh = zh
					a.qs.setLang(zh)
					a.qs.backend.RollbackLatest = func(string, bool) (string, error) { t.Fatal("unexpected rollback"); return "", nil }
					j.Tester = ui.NewTester(a.view, size[0], size[1])
					j.Frame()
					bounds(tr("查看明细", "Details"))
					bounds(tr("回滚此批次", "Roll back batch"))
					j.click(tr("回滚此批次", "Roll back batch"))
					bounds(tr("确认回滚", "Confirm rollback"))
					bounds(tr("取消", "Cancel"))
					j.visible(tr("恢复整批文件，不限当前项目。手动编辑过的文件将跳过。", "Restore this batch across projects? Manually edited files will be skipped."))
				})
			}
		}
	}
}

func TestQuickstartCheckedSourceWarning(t *testing.T) {
	a := quickTestApp(t)
	a.qs.checkResult = QuickstartCheckResult{Status: "ok", SourceLabel: "Claude Code"}
	tester := ui.NewTester(a.view, 900, 650)
	tester.Frame()
	if _, ok := tester.Find("会话来自 Claude Code，当前配置仅作用于 Codex。"); !ok {
		t.Fatal("missing checked source warning")
	}
}
