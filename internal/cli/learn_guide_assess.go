package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/johnwangggg/assay/internal/paths"
)

// Keep input filenames out of the journal. Generated inputs are reproducible
// from controlled receipts and the declared review criteria.
type guideInputs struct {
	Profile  fitInput      `json:"profile"`
	Receipts *receiptIndex `json:"receipts,omitempty"`
	Sheet    *loopRecord   `json:"sheet,omitempty"`
}

func (g *learnGuideSession) storeInputs(file string, x guideInputs) bool {
	if g.done || g.cmd.Context().Err() != nil || !learnStateSafe(g.home) {
		return false
	}
	lock, err := paths.Acquire(g.home, 0)
	if err != nil {
		return false
	}
	defer lock.Release()
	if !learnStateSafe(g.home) {
		return false
	}
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		return false
	}
	data, err := json.Marshal(x)
	return err == nil && len(data) <= 1<<20 && paths.WriteSecretFile(file, data) == nil
}

func (x guideInputs) review(path string, o learnOptions) *learnReport {
	src := readObservation(path, methodLimit)
	c := comparePracticeSources([][]byte{src}, []string{"single"}, nil)
	if c == nil {
		return nil
	}
	o.profile = "profile"
	o.evidence = "baseline"
	read := func(key string, limit int64) []byte {
		var data []byte
		if key == o.profile {
			data, _ = json.Marshal(x.Profile)
		} else if x.Sheet != nil {
			data, _ = json.Marshal(x.Sheet)
		} else {
			data, _ = json.Marshal(x.Receipts)
		}
		if int64(len(data)) > limit {
			return nil
		}
		return data
	}
	return o.assess(&learnReport{Status: "review_only", Comparison: c}, src, read)
}

func (g *learnGuideSession) prepare(alias, path string, o learnOptions, reopen bool, expected string) func() *learnReport {
	source := readObservation(path, methodLimit)
	if methodHash(source) != expected {
		return nil
	}
	plan := observability(source, o.revision, o.line)
	if plan == nil || len(plan.Plans) != 1 || !learnStateSafe(g.home) {
		return nil
	}
	p := plan.Plans[0]
	file := filepath.Join(g.home, "state", "learn", learnHash([]string{"guided-inputs-v1", alias, p.Digest})+".inputs.json")
	var inputs guideInputs
	if reopen {
		if strict.Unmarshal(readObservation(file, 1<<20), &inputs, strict.RejectUnknownMembers(true)) != nil {
			return nil
		}
	} else if !g.buildInputs(p, o.revision, &inputs) {
		return nil
	}
	reload := func() *learnReport {
		if reopen {
			var stored guideInputs
			if !learnStateSafe(g.home) || strict.Unmarshal(readObservation(file, 1<<20), &stored, strict.RejectUnknownMembers(true)) != nil || learnHash(stored) != learnHash(inputs) {
				return nil
			}
		}
		return inputs.review(path, o)
	}
	preview := reload()
	if preview == nil {
		return nil
	}
	if !reopen {
		f := inputs.Profile
		g.say("%s · 最低样本 %d · 预算 %d 分钟 · 预计 %d 分钟 · 随访 %d 天 · 目标降幅 %d 个百分点", "%s · Minimum %d · Budget %d min · Estimate %d min · Follow-up %d days · Target %d pp", g.label(p.Practice), f.Minimum, *f.Budget, *f.Estimate, f.FollowUp, f.Reduction)
		if g.ask("输入 SAVE 保存本地配置和编号凭据，回车仅本次使用", "Type SAVE to store local criteria and numbered receipts, Enter for this session only") == "SAVE" {
			if methodHash(readObservation(path, methodLimit)) != expected || !g.storeInputs(file, inputs) {
				g.say("配置未保存，已有文件不会覆盖。", "Inputs not saved. Existing files are preserved.")
				return nil
			}
			reopen = true
			g.say("配置已保存。下次选择恢复引导配置。", "Inputs saved. Choose Reopen next time.")
		}
	}
	return reload
}

func (g *learnGuideSession) assess(lead *practiceLead) bool {
	alias := g.ask("项目与实践别名，例如 parser-check", "Project/practice alias, e.g. parser-check")
	if !guideSlug(alias) {
		return false
	}
	var path, expected string
	if lead != nil {
		path, expected = g.guides[lead.Source-1], g.explored.Sources[lead.Source-1].SHA
	} else if len(g.guides) > 0 && g.explored != nil {
		path = g.ask("手册路径或 #编号，回车复用 #1 并核对版本", "Guide path or #number, Enter to reuse and check #1")
		if g.done {
			return true
		}
		if path == "" {
			path = "#1"
		}
		if strings.HasPrefix(path, "#") {
			n, err := strconv.Atoi(path[1:])
			if err != nil || n < 1 || n > len(g.guides) {
				return false
			}
			path, expected = g.guides[n-1], g.explored.Sources[n-1].SHA
		}
	} else {
		path = g.ask("方法文档路径", "Guide file path")
	}
	rev := g.ask("来源版本", "Source revision")
	if path == "" || path == "-" || rev == "" {
		return false
	}
	base := (learnOptions{}).run([]string{path})
	if base == nil || expected != "" && base.Comparison.Sources[0].SHA != expected {
		g.say("手册不可读或版本已变化，请重新选择。", "Guide unreadable or changed. Select it again.")
		return false
	}
	var line int
	if lead != nil {
		line = lead.Line
	} else {
		g.say("%s", "%s", learnText(*base, bool(g.learnLanguage), false))
		line = g.number("选择一条支持建议的原文行号", "Line number of a supporting recommendation", 1, methodLimit)
	}
	if line < 1 {
		return false
	}
	opts := learnOptions{focus: 1, line: line, revision: rev}
	mode := g.number("1 引导生成  2 已有评估与基线  3 恢复引导配置", "1 Build inputs  2 Existing profile and baseline  3 Reopen saved inputs", 1, 3)
	var reload func() *learnReport
	if mode == 2 {
		opts.profile = g.ask("评估配置文件", "Profile file")
		opts.evidence = g.ask("基线文件", "Baseline file")
		if opts.profile == "" || opts.evidence == "" {
			return false
		}
		reload = func() *learnReport { return opts.run([]string{path}) }
	} else if mode == 1 || mode == 3 {
		reload = g.prepare(alias, path, opts, mode == 3, base.Comparison.Sources[0].SHA)
	}
	if reload == nil || g.done {
		return false
	}
	r := reload()
	if r == nil || r.Review == nil || expected != "" && r.Comparison.Sources[0].SHA != expected {
		return false
	}
	g.report, g.reload, g.track, g.topics, g.result = r, reload, alias, len(r.Comparison.Families), nil
	g.book = makeRadarBook(alias, path, opts, r)
	return g.decide(r)
}
