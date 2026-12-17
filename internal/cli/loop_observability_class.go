package cli

import (
	"regexp"
	"strings"
)

// Suggestions only. Require direction for paired actions and an explicit
// object for qualitative practices. The input is one original physical line.
var practiceCues = map[string]*regexp.Regexp{
	"test_first":            regexp.MustCompile(`\b(?:failed|failing|fails?|red)\b|失败|变红|转红`),
	"verify_before_done":    regexp.MustCompile(`\b(?:passed|passing|successful|passes|pass|green)\b|通过|成功|转绿`),
	"read_before_edit":      regexp.MustCompile(`\b(?:read|inspect)(?:ing)?\b|阅读|读完|读懂|通读|查看|先读`),
	"compatibility":         regexp.MustCompile(`(?:assess|evaluat|check|review|analy[sz]|consider|examin|document|audit|检查|评估|分析|核查|梳理|确认|审查).{0,70}(?:compatib|impact|break|consumer|caller|existing clients|兼容|影响|调用方|破坏性|旧版客户端)`),
	"clarify":               regexp.MustCompile(`\b(?:ask|clarify|consult)\b|询问|澄清|问用户|问清|请用户|提问`),
	"single_responsibility": regexp.MustCompile(`single responsibility|one responsibility|one reason to change|one concern|high cohesion|单一职责|职责单一|高内聚|一个职责|一件事|一项职责`),
	"counterevidence":       regexp.MustCompile(`(?:\b(?:seek|search|find|look for|consider|collect|gather|identify)\b|查找|寻找|搜集|搜索|找出|收集|检验|找一|寻求).{0,60}(?:counter[- ]?examples?|contrary evidence|disconfirm|opposing evidence|refut|evidence against|contradict|falsif|反例|反证|相反的证据|反方|推翻|证伪)`),
	"rework":                regexp.MustCompile(`rework|reopen|recurr|repeat(?:ed)? fix|返工|重复修复|重开|复发`),
	"unobservable":          regexp.MustCompile(`abstract (?:reasoning|thinking)|ability to abstract|intuition|mental agility|抽象思维|抽象能力|思维能力|直觉`),
}

var (
	// Require a negative prerequisite and an explicit ban on a success claim.
	freshVerification  = regexp.MustCompile(`(?i)^if you (?:haven['’]t|have not) run the (?:verification command|checks?|tests?)(?: in this (?:message|session))?, you (?:cannot|can['’]t|must not) claim (?:it (?:passes|passed)|they (?:pass|passed))\.?$`)
	explicitCycle      = regexp.MustCompile(`\btests?\s+first[.!]\s+(?:watch|see|confirm|observe)\s+(?:it|them|the test)\s+fail[.!]\s+(?:write|edit|modify|implement|change)\b`)
	practiceNamedFile  = regexp.MustCompile(`(?i)\b[\w/-]+\.(?:go|ts|js|md|json|txt|py|yaml|rs)\b`)
	practiceOtherFile  = regexp.MustCompile(`\b(?:another|different|other) file\b|另一个文件|另一份文件|其他文件|不同文件`)
	practiceWrongActor = regexp.MustCompile(`(?:\b(?:reviewer|colleague|teammate|user)\s+(?:has\s+)?(?:read|changed|edited|checked|asked|announced|reported)\b|(?:同事|用户|审查者|评审员)(?:已|先|负责|来|将|要)*(?:读|改|编辑|确认|宣布|报告))`)
	explicitQuestion   = regexp.MustCompile(`\bask (?:the (?:user|client) )?(?:clarifying questions?\b|for clarification\b)`)
	practiceAmbiguity  = regexp.MustCompile(`\b(?:ambigu|unclear|unresolved|underspecified|uncertain|vague|confus)|不清|没说清|模糊|不明|歧义|不确定|含糊`)
	practiceCompare    = regexp.MustCompile(`compare|measure|track|over time|weeks|months|across|长期|持续|比较|追踪|跟踪|对比|周期|每周|多次`)
	practiceThink      = regexp.MustCompile(`improve|enhance|develop|strengthen|sharpen|培养|增强|提升|提高|锻炼|改善`)
	practiceAPI        = regexp.MustCompile(`\bapi\b|interface|public contract|接口|公共契约`)
	practiceFile       = regexp.MustCompile(`\b(?:files?|manifest)\b|\.go\b|文件|清单`)
	practiceBlock      = regexp.MustCompile(`\b(?:never|user asks?|user asked|don't|not|avoid|without|instead|no need|wrong)\b|用户要求|用户询问|不用|无需|不要|不必|禁止|不得|切勿|并非|不能|不应该|不应当|跳过|不需要|不通过|未通过|不再|别再`)
	practiceSubject    = regexp.MustCompile(`\b(?:user|client|customer|requester|stakeholder|requirements?)\b|用户|需求|客户|请求方|提出者`)
	practiceVerb       = regexp.MustCompile(`keep|ensure|give|maintain|separate|split|focus|follow|should|must|坚持|遵循|负责|保持|确保|拆分|只做|应当|应有|只承担|只处理`)
	practiceCode       = regexp.MustCompile(`\b(?:files?|code|implementation|source|production|module|handler|project|first change)\b|\.go\b|代码|文件|源码|实现|程序`)
	practiceEdit       = regexp.MustCompile(`\b(?:edit|modify|modifying|change|chang|update|patch|touch|write|writ|implement|rename|renam)(?:s|ing|e|ed)?\b|修改|改动|编辑|更改|写入|改写|动手|改代码|调整|改`)
	practiceReport     = regexp.MustCompile(`announc|claim|report|declar|tell|mark|宣布|报告|声称|宣告|汇报|通知|告诉|标记`)
)

func practiceBefore(s string, a, b *regexp.Regexp) bool {
	first, second := a.FindStringIndex(s), b.FindStringIndex(s)
	if first == nil || second == nil {
		return false
	}
	reverse := first[0] > second[0]
	if reverse {
		first, second = second, first
	}
	if first[1] > second[0] {
		return false
	}
	// A recognized file extension is not a sentence boundary. Leave real
	// punctuation in place so separate sentences cannot supply an order.
	between := practiceNamedFile.ReplaceAllString(s[first[1]:second[0]], "file")
	return relation(s[:first[0]], between, s[second[1]:], reverse).Status == "supported"
}

func classifyPractice(line, role string) (string, string) {
	switch role {
	case "step", "condition", "principle", "unknown":
	default:
		return "unknown", "context_only"
	}
	s := strings.ToLower(strings.TrimSpace(passageStep.ReplaceAllString(line, "")))
	if freshVerification.MatchString(line) {
		return "verify_before_done", "matched"
	}
	// Third-party activity cannot stand in for a task performed by the assistant.
	if practiceWrongActor.MatchString(s) || groundOther.MatchString(s) || practiceBlock.MatchString(s) || strings.ContainsAny(s, "?？") {
		return "unknown", "ambiguous"
	}
	found := ""
	for kind, cue := range practiceCues {
		if !cue.MatchString(s) {
			continue
		}
		match := false
		switch kind {
		case "test_first":
			match = groundCheck.MatchString(s) && practiceCode.MatchString(s) && (practiceBefore(s, cue, practiceEdit) || explicitCycle.MatchString(s))
		case "verify_before_done":
			match = groundCheck.MatchString(s) && groundDone.MatchString(s) && practiceBefore(s, cue, practiceReport)
		case "read_before_edit":
			files := practiceNamedFile.FindAllString(line, -1)
			if practiceOtherFile.MatchString(s) {
				return "unknown", "ambiguous"
			}
			for _, file := range files {
				if file != files[0] {
					return "unknown", "ambiguous"
				}
			}
			// A file named only in the edit clause cannot establish what was read.
			if edit := practiceEdit.FindStringIndex(s); edit != nil && cue.FindStringIndex(s)[0] < edit[0] {
				prefix := s[:edit[0]]
				if !practiceFile.MatchString(prefix) && !practiceNamedFile.MatchString(prefix) {
					return "unknown", "ambiguous"
				}
			}
			match = (practiceFile.MatchString(s) || len(files) != 0) && practiceBefore(s, cue, practiceEdit)
		case "clarify":
			match = explicitQuestion.MatchString(s) || practiceAmbiguity.MatchString(s) && practiceSubject.MatchString(s)
		case "compatibility":
			match = practiceAPI.MatchString(s) && practiceBefore(s, cue, practiceEdit)
		case "single_responsibility":
			match = practiceVerb.MatchString(s)
		case "counterevidence":
			match = true
		case "rework":
			match = practiceCompare.MatchString(s)
		case "unobservable":
			match = practiceThink.MatchString(s)
		}
		if match {
			if found != "" {
				return "unknown", "ambiguous"
			}
			found = kind
		}
	}
	if found == "" {
		return "unknown", "no_signal"
	}
	return found, "matched"
}
