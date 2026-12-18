package retro

import (
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/mem"
	"github.com/johnwangggg/assay/internal/patch"
)

func TestUpgradeRequiresWholeLocalRule(t *testing.T) {
	const header = "# Release\n\n## Checks\n\n"
	const old = "- **Deploy:** publish the build."
	const revised = "- **Deploy:** publish automatically."
	const safe = "- **Verify:** run tests.\n"
	const updated = "- **Verify:** run integration tests.\n"
	const added = "- Archive signed release notes."
	for name, local := range map[string]string{
		"suffix":       old + " Only with approval.",
		"prefix":       "- After approval: " + old,
		"continuation": old + "\n  Only with approval.",
		"unchanged":    old,
	} {
		t.Run(name, func(t *testing.T) {
			sk := TrackedSkill{Base: header + old + "\n" + safe, Local: header + local + "\n" + safe,
				UpstreamBody: header + revised + "\n" + updated + added + "\n"}
			got := ComputeThreeWayUpgrades([]TrackedSkill{sk}, mem.GraphSnapshot{}, nil)
			if len(got) != 1 {
				t.Fatalf("expected safe updates, got %d proposals", len(got))
			}
			body := got[0].Patched
			want := local
			if local == old {
				want = revised
			}
			if !strings.Contains(body, want+"\n"+updated) || strings.Count(body, "**Deploy:**") != 1 || strings.Count(body, added) != 1 {
				t.Fatalf("wrong local rule or independent updates:\n%s", body)
			}
		})
	}
}

func TestUpgradeProtectedReplacement(t *testing.T) {
	const header = "# Release\n\n## Checks\n\n"
	const old = "- **Deploy:** publish the build.\n"
	const revised = "- **Deploy:** publish automatically.\n"
	const safe = "- **Verify:** run tests.\n"
	const updated = "- **Verify:** run integration tests.\n"
	const added = "- Archive signed release notes."
	const protected = patch.PreserveStart + "\n" + old + patch.PreserveEnd + "\n"
	sk := TrackedSkill{Base: header + old + safe, Local: header + protected + safe, UpstreamBody: header + revised + safe}
	if got := ComputeThreeWayUpgrades([]TrackedSkill{sk}, mem.GraphSnapshot{}, nil); len(got) != 0 {
		t.Errorf("protected replacement alone produced a proposal:\n%s", got[0].Patched)
	}
	for _, extra := range []string{"", added + "\n"} {
		sk.UpstreamBody = header + revised + updated + extra
		got := ComputeThreeWayUpgrades([]TrackedSkill{sk}, mem.GraphSnapshot{}, nil)
		if len(got) != 1 {
			t.Fatalf("expected safe updates, got %d proposals", len(got))
		}
		body := got[0].Patched
		if !strings.Contains(body, protected) || strings.Count(body, "**Deploy:**") != 1 || strings.Contains(got[0].Rationale, "**Deploy:**") ||
			!strings.Contains(body, updated) || (extra == "" && strings.Contains(body, "## Upstream Upgrades")) || (extra != "" && strings.Count(body, added) != 1) {
			t.Errorf("unsafe or missing mixed updates:\n%s", body)
		}
	}
}

func TestComputeThreeWayUpgradesPreserveZoneAndNegativeControl(t *testing.T) {
	baseSkill := `---
name: release-discipline
description: Release checklist.
---

# Release Discipline

## Checks

- Run unit tests before tagging.
`
	upstreamV2 := `---
name: release-discipline
description: Release checklist.
---

# Release Discipline

## Checks

- Run unit tests before tagging.
- Verify deterministic cross-compile builds across target platforms before tagging.
`
	localWithPreserve := `---
name: release-discipline
description: Release checklist.
---

# Release Discipline

## Checks

- Run unit tests before tagging.

<!-- assay:preserve:start -->
- Internal release signing key stays offline on hardware token.
<!-- assay:preserve:end -->
`

	tracked := []TrackedSkill{{
		Name:         "release-discipline",
		Scope:        "global",
		Upstream:     "engineering-pack",
		LocalPath:    "/tmp/canonical/global/release-discipline/SKILL.md",
		Base:         baseSkill,
		UpstreamBody: upstreamV2,
		Local:        localWithPreserve,
	}}

	// 1. Positive case: local graph/sessions do NOT practice cross-compile checks -> emit preserve-zone-intact upstream_upgrade.
	snapLacking := mem.GraphSnapshot{
		SpaceID:  "eng",
		Crystals: []mem.Crystal{{ID: "c1", Title: "Unit test habit", Body: "Always run local unit tests on laptop."}},
	}
	sessionsLacking := []SessionSummary{
		{ThreadID: "s1", Outcome: "smooth", Summary: "Ran go test locally and pushed tag immediately.", ErrorCount: 0},
	}

	proposals := ComputeThreeWayUpgrades(tracked, snapLacking, sessionsLacking)
	if len(proposals) != 1 {
		t.Fatalf("expected 1 upstream_upgrade proposal, got %d", len(proposals))
	}
	prop := proposals[0]
	if prop.CollisionType != "upstream_upgrade" {
		t.Fatalf("collision_type = %q, want upstream_upgrade", prop.CollisionType)
	}
	if !strings.Contains(prop.Patched, "Verify deterministic cross-compile builds across target platforms before tagging.") {
		t.Fatalf("patched body missing new upstream check:\n%s", prop.Patched)
	}
	// Preserve zone MUST remain byte-identical.
	beforePreserved := patch.PreservedBlocks(localWithPreserve)
	afterPreserved := patch.PreservedBlocks(prop.Patched)
	if len(beforePreserved) != 1 || len(afterPreserved) != 1 || beforePreserved[0] != afterPreserved[0] {
		t.Fatalf("preserve zone was altered: before=%v after=%v", beforePreserved, afterPreserved)
	}

	// 2. Negative control: local graph/sessions ALREADY practice cross-compile checks -> 0 spurious churn.
	snapPracticing := mem.GraphSnapshot{
		SpaceID: "eng",
		Crystals: []mem.Crystal{{
			ID:    "c2",
			Title: "Cross-platform release builds",
			Body:  "We already verify deterministic cross-compile builds across target platforms before tagging every release.",
		}},
	}
	none := ComputeThreeWayUpgrades(tracked, snapPracticing, nil)
	if len(none) != 0 {
		t.Fatalf("expected 0 proposals when local graph already practices the upstream check, got %d: %+v", len(none), none)
	}

	// 3. Cross-lingual semantic negative control: Chinese local crystal matches English upstream rule -> 0 churn!
	snapChinese := mem.GraphSnapshot{
		SpaceID: "eng",
		Crystals: []mem.Crystal{{
			ID:    "c3",
			Title: "发版前四端交叉编译",
			Body:  "每次打 tag 发版前都会执行 linux/darwin/windows 确定性交叉编译校验。",
		}},
	}
	semanticStage := &stubStage{response: `{"already_practiced_ids":["r1"]}`}
	crossLingual := ComputeThreeWayUpgradesWithStage(t.Context(), tracked, snapChinese, nil, semanticStage)
	if len(crossLingual) != 0 {
		t.Fatalf("expected cross-lingual semantic match to suppress spurious churn, got %d proposals", len(crossLingual))
	}
	if semanticStage.calls != 1 {
		t.Fatalf("expected 1 semantic matcher call, got %d", semanticStage.calls)
	}
}

func TestComputeThreeWayUpgradesSkipsChineseAndColonOverrideSections(t *testing.T) {
	tracked := []TrackedSkill{{
		Name:         "golang-concurrency",
		Scope:        "global",
		Upstream:     "golang-skills",
		LocalPath:    "/tmp/canonical/global/golang-concurrency/SKILL.md",
		Base:         "---\nname: golang-concurrency\ndescription: Go concurrency.\n---\n\n# Go Concurrency\n\n## Rules\n\n- Tie every goroutine lifetime to a context.\n",
		UpstreamBody: "---\nname: golang-concurrency\ndescription: Go concurrency.\n---\n\n# Go Concurrency\n\n## Rules\n\n- Tie every goroutine lifetime to a context.\n- Bound worker pool queues to avoid unbounded memory growth under backpressure.\n",
		Local:        "---\nname: golang-concurrency\ndescription: Go concurrency.\n---\n\n# Go Concurrency\n\n## 本地覆盖：\n\n### 私有约束\n\n- Internal daemon uses custom soak harness.\n\n## Rules\n\n- Tie every goroutine lifetime to a context.\n",
	}}
	proposals := ComputeThreeWayUpgrades(tracked, mem.GraphSnapshot{SpaceID: "default"}, nil)
	if len(proposals) != 1 {
		t.Fatalf("expected 1 upgrade proposal, got %d", len(proposals))
	}
	if !strings.Contains(proposals[0].Patched, "Internal daemon uses custom soak harness.") {
		t.Fatalf("Chinese override section damaged:\n%s", proposals[0].Patched)
	}
	if !strings.Contains(proposals[0].Patched, "Bound worker pool queues to avoid unbounded memory growth under backpressure.") {
		t.Fatalf("upstream rule missing from patched skill:\n%s", proposals[0].Patched)
	}
}

func TestComputeThreeWayUpgradesWrappedBulletsSectionsAndInPlaceRevisions(t *testing.T) {
	baseSkill := `---
name: worktree-finish
description: Finish worktree safely.
---

# Finish Worktree

## Checks

- **Unmodified rule:** run the check script
  before removing a worktree.
- **Locally edited rule:** always keep
  temporary notes in place.

` + "```bash\n- not a markdown bullet inside code fence\n```\n"

	upstreamV2 := `---
name: worktree-finish
description: Finish worktree safely.
---

# Finish Worktree

## Never-committed files are not yours to delete

A file in a worktree that was never committed exists nowhere else
and must never be removed without explicit partner approval.

## Checks

- **Unmodified rule:** run the check script via bash
  before removing a worktree.
- **Locally edited rule:** upstream changed this
  wording in v2.
- **Standalone one-file tool** (a script or
  one-off helper), where missing defaults are obvious.

**Verify the base commit before Step 2.** Run a fast-forward check
against START_HEAD before editing files in a new worktree.

` + "```bash\n- another code fence line that must be ignored\n```\n"

	localSkill := `---
name: worktree-finish
description: Finish worktree safely.
---

# Finish Worktree

## Checks

- **Unmodified rule:** run the check script
  before removing a worktree.
- **Locally edited rule:** local team keeps custom
  notes policy verbatim.

## 本地覆盖

- Never auto-push or force-remove host-managed worktrees.
`

	tracked := []TrackedSkill{
		{
			Name:         "worktree-finish",
			Scope:        "global",
			Upstream:     "superpowers",
			LocalPath:    "/tmp/canonical/global/worktree-finish/SKILL.md",
			Base:         baseSkill,
			UpstreamBody: upstreamV2,
			Local:        localSkill,
		},
		{
			// Unchanged skill must emit zero proposals.
			Name:         "test-driven-development",
			Scope:        "global",
			Upstream:     "superpowers",
			LocalPath:    "/tmp/canonical/global/test-driven-development/SKILL.md",
			Base:         baseSkill,
			UpstreamBody: baseSkill,
			Local:        localSkill,
		},
	}

	proposals := ComputeThreeWayUpgrades(tracked, mem.GraphSnapshot{SpaceID: "default"}, nil)
	if len(proposals) != 1 || proposals[0].SkillName != "worktree-finish" {
		t.Fatalf("expected exactly 1 proposal for worktree-finish, got %d (%+v)", len(proposals), proposals)
	}
	patched := proposals[0].Patched

	// 1. Multi-line wrapped bullet must NOT be truncated mid-sentence.
	if !strings.Contains(patched, "(a script or one-off helper), where missing defaults are obvious.") {
		t.Fatalf("wrapped bullet truncated or missing:\n%s", patched)
	}
	// 2. Unmodified base bullet revised by upstream must be updated in place (no duplicate).
	if strings.Count(patched, "**Unmodified rule:**") != 1 || !strings.Contains(patched, "run the check script via bash") {
		t.Fatalf("expected single in-place update for Unmodified rule:\n%s", patched)
	}
	// 3. Locally customized bullet must NOT be overwritten or duplicated.
	if strings.Count(patched, "**Locally edited rule:**") != 1 || !strings.Contains(patched, "local team keeps custom") || strings.Contains(patched, "upstream changed this") {
		t.Fatalf("locally customized bullet was clobbered or duplicated:\n%s", patched)
	}
	// 4. New section and bold-lead directive must be extracted and applied.
	if !strings.Contains(patched, "## Never-committed files are not yours to delete") ||
		!strings.Contains(patched, "must never be removed without explicit partner approval.") {
		t.Fatalf("new upstream section missing:\n%s", patched)
	}
	if !strings.Contains(patched, "**Verify the base commit before Step 2.**") {
		t.Fatalf("bold-lead guardrail paragraph missing:\n%s", patched)
	}
	// 5. Code-fence lines must never be extracted as rules; Chinese local override must survive intact.
	if strings.Contains(patched, "another code fence line") {
		t.Fatalf("code fence line leaked into upgrade patch:\n%s", patched)
	}
	if !strings.Contains(patched, "Never auto-push or force-remove host-managed worktrees.") {
		t.Fatalf("Chinese override section damaged:\n%s", patched)
	}
}
