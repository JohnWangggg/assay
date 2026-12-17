package cli

import (
	"regexp"
	"strings"
)

var (
	clarificationAction = regexp.MustCompile(`\b(?:ask (?:the (?:user|customer|requester) )?(?:for )?(?:clarifying questions?|clarification)|seek clarification|clarify (?:the |any )?(?:requirements?|unclear|ambigu)|ask (?:the )?(?:user|requester|customer)\b)|(?:向|跟|与|请)用户.{0,10}(?:确认|澄清|提问|问清|询问)|问用户|询问用户|澄清需求|追问用户|向需求方确认|提出澄清问题`)
	clarificationBan    = regexp.MustCompile(`\b(?:do not|don't|never|avoid|skip)\s+(?:ask(?:ing)?|seek(?:ing)? clarification|clarif(?:y|ying))\b|(?:不应|不要|无需|不必|禁止|不得|切勿|别|不用)(?:再|主动|先)?(?:向用户|问用户|询问|追问|澄清|提出澄清问题)`)
	thirdParty          = regexp.MustCompile(`\b(?:user|reviewer|client|teammate|manager|colleague) (?:asks?|asked|should ask|must ask|will ask|seeks?|should clarify)\b|(?:由|让|要求|请)(?:用户|同事|主管|评审者)(?:先|来|主动)?(?:问|向|询问|提问|澄清)|用户(?:向|要求|询问|提出|发问|追问)|同事`)
	ambiguousStance     = regexp.MustCompile(`\b(?:might|maybe|consider whether|instead of|example|rather than|whether to|unless|except)\b|反例|例如|举例|要不要|是否应该|不确定是否|并非|除非|例外|[?？]`)
	highRisk            = regexp.MustCompile(`\b(?:high[- ]risk|irreversible|destructive|high stakes)\b|高风险|风险高|不可逆|破坏性`)
	lowRisk             = regexp.MustCompile(`\b(?:low[- ]risk|reversible|low stakes)\b|低风险|风险低|(?:^|[^不])可逆`)
	clarifyObject       = regexp.MustCompile(`clarif|澄清|确认需求|问清|追问用户`)
	mixedAdvice         = regexp.MustCompile(`\b(?:but|however|instead|or else)\b|但是|而是|不过|但要|改为|而应`)
	afterContext        = regexp.MustCompile(`\b(?:after|once|when)\b.{0,100}\b(?:initial dump|context (?:is )?provided|gathering context)\b|收集.{0,8}上下文后`)
	formatMismatch      = regexp.MustCompile(`communication type.{0,60}(?:doesn't match|does not match|no match)|格式.{0,10}不匹配`)
	generalCue          = regexp.MustCompile(`\b(?:always|every time|in all cases|never)\b|始终|一律|总是|任何情况`)
	conditionalCue      = regexp.MustCompile(`\b(?:if|when|before|after|once|for|only|during|prior to|whenever|until)\b|仅|若|如果|当|时|之前|之后|才`)
	forbiddenBlock      = regexp.MustCompile(`^(?:forbidden|never|do not|don't|avoid|禁止|不可|切勿|不要)(?:\b|[:：]|$)`)
)

// Interpret only explicit recommendations. The same theme can have both
// positive and negative advice, but absence of an action is not opposition.
func convergenceCue(line, role string) (string, string, string) {
	switch role {
	case "step", "principle", "condition", "unknown":
	default:
		return "", "", ""
	}
	s := strings.ToLower(strings.TrimSpace(passageStep.ReplaceAllString(strings.TrimSpace(line), "")))
	s = strings.ReplaceAll(strings.Trim(s, "*_ "), "’", "'")
	if thirdParty.MatchString(s) || ambiguousStance.MatchString(s) || highRisk.MatchString(s) && lowRisk.MatchString(s) {
		return "", "", ""
	}
	practice, why := classifyPractice(line, role)
	if clarificationBan.MatchString(s) {
		if !mixedAdvice.MatchString(s) && clarifyObject.MatchString(s) && !strings.Contains(s, "do not avoid") && !strings.Contains(s, "不要不") {
			return "clarify", "oppose", inlineCondition(s)
		}
		return "", "", ""
	}
	if why == "ambiguous" || practice == "unobservable" {
		return "", "", ""
	}
	if practice == "unknown" {
		if !clarificationAction.MatchString(s) || !practiceAmbiguity.MatchString(s) && !strings.Contains(s, "clarif") && !strings.Contains(s, "澄清") && !strings.Contains(s, "确认需求") {
			return "", "", ""
		}
		practice = "clarify"
	}
	return practice, "support", inlineCondition(s)
}

type adviceBlock struct {
	heading, marker int
	blocked         [6]bool
	level           int
	avoid           bool
}

// A prohibition heading may itself contain an explicit list of alternatives.
// Unindexed fence or quote text cannot flip the decision.
func (b *adviceBlock) skip(row documentRole, line string) bool {
	s := strings.ToLower(strings.TrimSpace(line))
	label := strings.Trim(s, "#*_ \t:：")
	if row.Role == "heading" {
		b.heading, b.marker = row.Start, 0
		b.level = len(s) - len(strings.TrimLeft(s, "#"))
		clear(b.blocked[b.level-1:])
		b.blocked[b.level-1] = forbiddenBlock.MatchString(label) || strings.HasPrefix(label, "禁止")
		b.avoid = false
		for _, blocked := range b.blocked {
			b.avoid = b.avoid || blocked
		}
		return true
	}
	switch label {
	case "never", "do not", "avoid", "禁止", "不要":
		b.avoid, b.marker = true, row.Start
		return true
	case "instead", "do instead", "替代做法", "改为":
		b.avoid, b.marker = false, row.Start
		return true
	}
	return b.avoid
}

func inlineCondition(s string) string {
	switch {
	case formatMismatch.MatchString(s):
		return "format_mismatch"
	case afterContext.MatchString(s):
		return "after_context"
	case highRisk.MatchString(s):
		return "high_risk"
	case lowRisk.MatchString(s):
		return "low_risk"
	case practiceAmbiguity.MatchString(s) || strings.Contains(s, "ambiguit"):
		return "ambiguity"
	case conditionalCue.MatchString(strings.ReplaceAll(s, "ask for clarification", "ask")):
		return "other_condition"
	case generalCue.MatchString(s):
		return "always"
	default:
		return "unspecified"
	}
}
