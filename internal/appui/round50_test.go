package appui

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Observe backend calls at the pointer boundary: a correct final state can
// hide a write on the first click, a duplicate write or a wrong destination.
type quickJourney struct {
	t *testing.T
	*ui.Tester
	calls         []string
	clicks        int
	width, height int
}

func startQuickJourney(t *testing.T, projects []QuickstartProject, stamp string) *quickJourney {
	t.Helper()
	return startQuickJourneyAt(t, projects, stamp, 1080, 740, 0, true, "")
}

func startQuickJourneyAt(t *testing.T, projects []QuickstartProject, stamp string, width, height, skin int, zh bool, detail string) *quickJourney {
	t.Helper()
	a := buildFixtureAppForRender(t, "quickstart", skin)
	a.zh = zh
	j := &quickJourney{t: t, width: width, height: height}
	active := map[string]bool{}
	status := func(path string) QuickstartGuardState {
		return QuickstartGuardState{ProjectPath: path, DefaultTarget: "codex", Hosts: []QuickstartGuardHost{
			{Target: "codex", Label: "Codex", ConfigFile: ".codex/hooks.json"},
			{Target: "omp", Label: "OMP", ConfigFile: ".omp/guard.mjs", Active: active[path]},
		}}
	}
	a.qs = newQuickstartState(&QuickstartBackend{
		ListProjects: func() []QuickstartProject { return slices.Clone(projects) },
		RunCheck: func(path string, zh bool) QuickstartCheckResult {
			j.calls = append(j.calls, "check:"+path)
			if path == "" {
				return QuickstartCheckResult{}
			}
			return QuickstartCheckResult{Status: "ok", Full: 1, Unverified: 1, Detail: detail}
		},
		GuardStatus: func(path string) QuickstartGuardState {
			j.calls = append(j.calls, "status:"+path)
			return status(path)
		},
		GuardToggle: func(path, target string, enable, zh bool) (QuickstartGuardState, string, error) {
			j.calls = append(j.calls, fmt.Sprintf("guard:%s:%s:%t", path, target, enable))
			active[path] = enable
			return status(path), "", nil
		},
		SkillsState: func() QuickstartSkillsState { return QuickstartSkillsState{LatestStamp: stamp} },
		RollbackLatest: func(batch string, zh bool) (string, error) {
			j.calls = append(j.calls, "rollback:"+batch)
			stamp = ""
			return "", nil
		},
	}, zh)
	j.Tester = ui.NewTester(a.view, width, height)
	j.Frame()
	return j
}

func (j *quickJourney) expect(want ...string) {
	j.t.Helper()
	j.t.Logf("clicks=%d calls=%q", j.clicks, j.calls)
	if !slices.Equal(j.calls, want) {
		j.t.Fatalf("want calls %q, got %q", want, j.calls)
	}
	j.calls = nil
}

func (j *quickJourney) visible(label string) ui.Rect {
	j.t.Helper()
	r, ok := j.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > float32(j.width) || r.Y+r.H > float32(j.height) {
		j.t.Fatalf("%q missing or outside viewport: %+v", label, r)
	}
	return r
}

func (j *quickJourney) click(label string, want ...string) {
	j.t.Helper()
	j.visible(label)
	if err := j.Click(label); err != nil {
		j.t.Fatal(err)
	}
	j.clicks++
	j.Frame()
	j.t.Log(label)
	j.expect(want...)
}

func TestQuickstartEmptyColdStart(t *testing.T) {
	j := startQuickJourney(t, nil, "")
	j.expect("check:")
	for _, label := range []string{"暂无可分析的会话", "证据不足", "没有可用的项目或宿主，无法更改配置。", "暂无缓存", "暂无可回滚批次"} {
		j.visible(label)
	}
	j.click("重新体检", "check:")
	for _, label := range []string{"开启守卫", "关闭守卫", "回滚此批次", "全套通过"} {
		if _, ok := j.Find(label); ok {
			t.Errorf("unexpected empty-state control or claim %q", label)
		}
	}
}

func TestQuickstartConfirmedDestinations(t *testing.T) {
	projects := []QuickstartProject{{Path: "/a/demo", Name: "demo", Source: "Codex"}, {Path: "/b/demo", Name: "demo", Source: "Codex"}}
	j := startQuickJourney(t, projects, "20261217T090000Z")
	j.expect("check:/a/demo", "status:/a/demo")
	labels := projectLabels(projects)
	j.click(labels[0])
	j.click(labels[1], "check:/b/demo", "status:/b/demo")
	j.click("OMP")
	j.click("重新体检", "check:/b/demo", "status:/b/demo")
	j.visible("1 / 2 个改动周期通过全套测试")
	j.visible("需关注")
	j.visible("会话来自 Codex，当前配置仅作用于 OMP。")
	j.click("开启守卫")
	j.visible(".omp/guard.mjs")
	j.click("取消")
	j.click("开启守卫")
	j.click("确认开启", "guard:/b/demo:omp:true")
	j.visible("已开启")
	j.click("关闭守卫")
	j.visible("关闭守卫并恢复原配置？若文件已变更会停止。")
	j.click("取消")
	j.visible("已开启")
	j.click("关闭守卫")
	j.click("确认关闭", "guard:/b/demo:omp:false")
	j.visible("未开启")
	j.click("回滚此批次")
	j.visible("全局历史 · 最近批次")
	j.visible("恢复整批文件，不限当前项目。手动编辑过的文件将跳过。")
	j.click("取消")
	j.click("回滚此批次")
	j.visible("20261217T090000Z")
	j.click("确认回滚", "rollback:20261217T090000Z")
	j.visible("暂无可回滚批次")
}

// Find measures the text, not the clickable padding around it.
func (j *quickJourney) buttonBounds(label string) ui.Rect {
	j.t.Helper()
	button, ok := j.AccessByRole(ui.RoleButton, label)
	if !ok || button.Disabled || button.Bounds.W <= 0 || button.Bounds.H <= 0 {
		j.t.Fatalf("missing or inactive button %q: %+v", label, button.Bounds)
	}
	return button.Bounds
}

func TestQuickstartConfirmationHitboxes(t *testing.T) {
	for _, size := range [][2]int{{1080, 740}, {900, 650}} {
		for skin := 0; skin < 3; skin++ {
			for _, zh := range []bool{true, false} {
				testQuickstartHitboxes(t, size[0], size[1], skin, zh)
			}
		}
	}
}

func testQuickstartHitboxes(t *testing.T, width, height, skin int, zh bool) {
	tr := (&app{zh: zh}).tr
	enable, confirmEnable := tr("开启守卫", "Enable guard"), tr("确认开启", "Confirm enable")
	for _, tc := range []struct{ action, confirm, write string }{
		{enable, confirmEnable, "guard:/a/demo:codex:true"},
		{tr("关闭守卫", "Disable guard"), tr("确认关闭", "Confirm disable"), "guard:/a/demo:omp:false"},
		{tr("回滚此批次", "Roll back batch"), tr("确认回滚", "Confirm rollback"), "rollback:batch"},
	} {
		name := fmt.Sprintf("%dx%d/skin%d/%s", width, height, skin, tc.action)
		t.Run(name, func(t *testing.T) {
			start := func(t *testing.T) *quickJourney {
				j := startQuickJourneyAt(t, []QuickstartProject{{Name: "demo", Path: "/a/demo"}}, "batch", width, height, skin, zh, "1 / 2")
				j.expect("check:/a/demo", "status:/a/demo")
				if tc.write == "guard:/a/demo:omp:false" {
					j.click("OMP")
					j.click(enable)
					j.click(confirmEnable, "guard:/a/demo:omp:true")
				}
				return j
			}
			t.Run("explicit", func(t *testing.T) {
				j := start(t)
				j.click(tc.action)
				j.click(tc.confirm, tc.write)
			})
			j := start(t)
			r := j.buttonBounds(tc.action)
			// Replay the reported offsets relative to the actual button, not the window.
			x, y := r.X+9, r.Y+15
			if tc.write == "rollback:batch" {
				x = r.X + 18
			}
			j.ClickAt(x, y)
			j.clicks++
			j.Frame()
			j.expect()
			c := j.buttonBounds(tc.confirm)
			cancel := j.buttonBounds(tr("取消", "Cancel"))
			if !cancel.Contains(x, y) {
				t.Errorf("cancel %+v misses repeated click at %.2f,%.2f", cancel, x, y)
			}
			dx := min(r.X+r.W, c.X+c.W) - max(r.X, c.X)
			dy := min(r.Y+r.H, c.Y+c.H) - max(r.Y, c.Y)
			t.Logf("original=%+v confirm=%+v click=(%.2f,%.2f) overlap=%t", r, c, x, y, dx > 0 && dy > 0)
			if dx > 0 && dy > 0 {
				t.Errorf("confirmation overlaps original by %.2f x %.2f", dx, dy)
			}
			j.ClickAt(x, y)
			j.clicks++
			j.Frame()
			j.expect()
		})
	}
}

func TestQuickstartRepeatedCenterClickDoesNotConfirm(t *testing.T) {
	for _, label := range []string{"开启守卫", "回滚此批次"} {
		t.Run(label, func(t *testing.T) {
			j := startQuickJourney(t, []QuickstartProject{{Name: "demo", Path: "/a/demo"}}, "batch")
			j.expect("check:/a/demo", "status:/a/demo")
			r := j.visible(label)
			j.click(label)
			j.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			j.clicks++
			j.Frame()
			j.expect()
		})
	}
}

func TestQuickstartRefreshReplacesArmedProject(t *testing.T) {
	projects := []QuickstartProject{{Name: "demo", Path: "/a/demo"}}
	j := startQuickJourney(t, projects, "batch")
	j.expect("check:/a/demo", "status:/a/demo")
	j.click("开启守卫")
	old := j.visible("确认开启")
	// The replacement has the same display name and position, but not the same path.
	projects[0].Path = "/b/demo"
	j.click("刷新", "check:/b/demo", "status:/b/demo")
	if _, ok := j.Find("确认开启"); ok {
		t.Fatal("replacement inherited consent")
	}
	j.ClickAt(old.X+old.W/2, old.Y+old.H/2)
	j.clicks++
	j.Frame()
	j.expect()
}

func TestQuickstartToViolationRows(t *testing.T) {
	j := startQuickJourney(t, []QuickstartProject{{Name: "demo", Path: "/a/demo"}}, "")
	j.expect("check:/a/demo", "status:/a/demo")
	j.click("总览")
	j.click("查看全部违规记录")
	j.visible("1 / 2 条")
	j.visible("sample-cli")
	if _, ok := j.Find("修 Bug 前先跑一次失败测试确认复现。"); ok {
		t.Fatal("compliant row in violations")
	}
}
