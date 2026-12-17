package cli

import (
	"context"
	"encoding/json"
	strict "encoding/json/v2"
	"strings"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

func (g *learnGuideSession) explain() bool {
	if g.result == nil {
		g.say("请先选择 5 验证，或 d 查看演示。", "Run 5 to verify or d for the demo first.")
		return true
	}
	name := g.ask("仅将刚才报告的计数发给本机模型，输入已配置的本机网关名，留空取消", "Send only summary counts to a configured local model. Gateway name or blank to cancel")
	if name == "" || g.done {
		return true
	}
	old := g.cmd.ErrOrStderr()
	defer g.cmd.SetErr(old)
	client := localMethodStage(g.cmd, name)
	var result string
	if client != nil {
		result = rankGuideFacts(g.cmd.Context(), client, g.learnLanguage, g.result)
	}
	if result == "" {
		g.say("本机解释不可用，原判断保持不变。", "Local explanation unavailable. Original findings unchanged.")
		return true
	}
	g.say("本机模型选择的复核重点\n%s", "Review priorities selected locally\n%s", result)
	return true
}

// Only nonzero aggregate counts and fixed codes cross the loopback boundary.
func rankGuideFacts(ctx context.Context, stage llm.Stage, l learnLanguage, v *practiceResult) string {
	var options []guideFact
	for _, f := range []guideFact{
		{"unknown_order", v.Later.Unknown, l.pick("补齐任务顺序，再判断行为变化。", "Check missing task order before interpreting change.")},
		{"over_budget", v.Over, l.pick("核对超预算任务。", "Inspect over-budget tasks.")},
		{"feedback_over_budget", v.FeedbackOver, l.pick("复查反馈中报告的超支。", "Inspect reported budget overruns in feedback.")},
		{"adjustment_missed", v.AdjustmentMissed, l.pick("核查本地调整未落实的步骤。", "Check the missed local adjustment.")},
		{"missing_duration", v.Later.Eligible - v.Timed, l.pick("补齐耗时，避免低估成本。", "Review missing durations before estimating cost.")},
		{"counterexamples", v.Counterexamples, l.pick("先检查反例和负面反馈。", "Examine negative reports and counterexamples.")},
		{"eligible", v.Later.Eligible, l.pick("复核任务是否具有可比性。", "Review task comparability.")},
	} {
		if f.Count > 0 {
			options = append(options, f)
		}
	}
	if len(options) == 0 {
		return ""
	}
	data, _ := json.Marshal(options)
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	reply, err := stage.Call(ctx, `Prioritize one to three review concerns from the supplied codes. Return only JSON {"codes":["code"]} using distinct input codes.`, string(data), "")
	if err != nil || len(reply) > 1024 {
		return ""
	}
	var out struct {
		Codes []string `json:"codes"`
	}
	if strict.Unmarshal(reply, &out, strict.RejectUnknownMembers(true)) != nil || len(out.Codes) < 1 || len(out.Codes) > 3 {
		return ""
	}
	valid := map[string]string{}
	for _, f := range options {
		valid[f.Code] = f.message
	}
	var lines []string
	for _, key := range out.Codes {
		if valid[key] == "" {
			return ""
		}
		lines = append(lines, "  · "+valid[key])
		delete(valid, key)
	}
	return strings.Join(lines, "\n")
}

type guideFact struct {
	Code    string `json:"code"`
	Count   int    `json:"count"`
	message string
}
