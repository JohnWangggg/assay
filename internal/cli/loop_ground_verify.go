package cli

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Zero-based byte ranges in the original anchor line, end exclusive.
type actionSpan struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

func locateAction(line, quote string) (*actionSpan, string) {
	if strings.TrimSpace(quote) == "" || !utf8.ValidString(quote) {
		return nil, "quote_missing"
	}
	pos := strings.Index(line, quote)
	if pos < 0 {
		return nil, "not_verbatim"
	}
	if strings.LastIndex(line, quote) != pos {
		return nil, "quote_ambiguous"
	}
	return &actionSpan{pos, pos + len(quote)}, ""
}

var (
	groundOther       = regexp.MustCompile(`(?i)\b(?:teammate|reviewer|manager|colleague|operator|customer|maintainer|third party)\b|同事|主管|审查者|审核员|其他人|项目经理`)
	groundUser        = regexp.MustCompile(`(?i)\buser\b|用户`)
	correctionSubject = regexp.MustCompile(`(?i)\buser\s+(?:(?:explicitly|then|now|again)\s+)?(?:corrects?|disputes?|rejects?|points? out|reports?|says?|challenges?)\b|\bcorrection from (?:the )?user\b|用户(?:明确|再次|随后|主动|提出|已|又|向助手)*(?:纠正|指出|纠错|更正|反驳|反馈|报告|质疑|表示)`)
	correctionObject  = regexp.MustCompile(`(?i)\b(?:correct|correcting|corrects|tell|ask|notify|inform) (?:the )?user\b|(?:纠正|更正|要求|请|让|向|替|代替)用户`)
	groundRecipient   = regexp.MustCompile(`(?i)\b(?:tell(?:ing)?|inform(?:ing)?|notify(?:ing)?|to) (?:the )?user\b|(?:向|告诉|通知|回复|对|给)用户`)
	groundDeny        = regexp.MustCompile(`(?i)\b(?:not|without|avoid|no|instead|don't|never|neither|shouldn't|cannot|didn't)\b|未能|没有|不可|并未|尚未|不许|不准|并非|尚不|不通过|未通过|不应|反例|错误示范`)
	groundEdit        = regexp.MustCompile(`(?i)\b(?:edit|modify|change|update|patch|write|revise|touch|alter|add|save|rewrite|fix|adjust|amend|create|replace|add to|editing|modifying|changing|writing|updating|touching)\b|改|写|编辑|调整|新增|更新|补充|添加|保存|修订|替换`)
	groundFile        = regexp.MustCompile(`(?i)\b(?:files?|code|implementation|source|project|repository|config|configuration|readme|script)\b|\.[a-z]{1,6}\b|文件|代码|实现|源码|配置|脚本|文档`)
	groundGo          = regexp.MustCompile(`(?i)[\w/-]+\.go\b|\bgo (?:implementation|source|production|non-test)\b|(?:实现|非测试|生产)\s*go\s*文件|go\s*(?:实现|生产|源)文件`)
	groundTestGo      = regexp.MustCompile(`(?i)_test\.go\b|\bgo (?:test|regression test) files?\b|go\s*测试文件`)
	groundCheck       = regexp.MustCompile(`(?i)\b(?:tests?|suite|build|checks?|ci|regression|compilation)\b|测试|用例|构建|检查|编译|回归`)
	groundPass        = regexp.MustCompile(`(?i)\b(?:green|pass(?:es|ed|ing)?|successful(?:ly)?|succeed(?:s|ed)?|zero failures)\b|成功|通过|全绿|变绿|转绿`)
	groundFail        = regexp.MustCompile(`(?i)\b(?:red|fail(?:s|ed|ing|ure)?)\b|失败|变红|转红|报错`)
	groundClaim       = regexp.MustCompile(`(?i)\b(?:report|announce|say|declare|claim|confirm|notify|tell|inform|mark|state|communicate|reporting|announcing|telling)\b|汇报|报告|声称|宣称|宣布|告知|通知|回复|告诉|说明|声明|表示`)
	groundDone        = regexp.MustCompile(`(?i)\b(?:done|finished|complete|completed|completion|fixed|resolved)\b|完成|修好|完工|已修复|搞定|已解决`)
	groundDispute     = regexp.MustCompile(`(?i)\b(?:correction|corrects?|disputes?|rejects?|wrong|incorrect|mistake|still broken)\b|纠正|纠错|有误|指出|反驳|不对|仍然|仍未`)
)

// These are plausibility checks on the quoted words, never a substitute for
// a human reading of the scope, identity of the test or task evidence.
func actionMeaning(event, text string) bool {
	switch event {
	case "go_test_edit":
		return groundEdit.MatchString(text) && groundTestGo.MatchString(text)
	case "go_non_test_edit":
		return groundEdit.MatchString(text) && groundGo.MatchString(text) && !groundTestGo.MatchString(text)
	case "change":
		return groundEdit.MatchString(text) && groundFile.MatchString(text)
	case "check_failed":
		return groundCheck.MatchString(text) && groundFail.MatchString(text) && !groundPass.MatchString(text)
	case "check_passed":
		return groundCheck.MatchString(text) && groundPass.MatchString(text) && !groundFail.MatchString(text)
	case "completion":
		return groundClaim.MatchString(text) && groundDone.MatchString(text)
	case "correction":
		return groundUser.MatchString(text) && groundDispute.MatchString(text)
	}
	return false
}

func verifyActionPair(anchor, before, after, role, quoteA, quoteB string) (*actionSpan, *actionSpan, string) {
	a, errA := locateAction(anchor, quoteA)
	b, errB := locateAction(anchor, quoteB)
	if errA != "" {
		return a, b, errA
	}
	if errB != "" {
		return a, b, errB
	}
	if a.Start < b.End && b.Start < a.End {
		return a, b, "overlap"
	}
	switch role {
	case "step", "principle", "unknown":
	default:
		return a, b, "context_only"
	}
	if semanticNegative.MatchString(anchor) || groundDeny.MatchString(anchor) {
		return a, b, "negated"
	}
	// Strip only the cited user correction before testing for extra actors.
	actors := anchor
	if before == "correction" || after == "correction" {
		correction := quoteA
		if after == "correction" {
			correction = quoteB
		}
		if !correctionSubject.MatchString(correction) || correctionObject.MatchString(anchor) {
			return a, b, "actor"
		}
	}
	if before == "correction" {
		actors = strings.Replace(actors, quoteA, "", 1)
	} else if after == "correction" {
		actors = strings.Replace(actors, quoteB, "", 1)
	}
	if groundOther.MatchString(anchor) || groundUser.MatchString(groundRecipient.ReplaceAllString(actors, "")) {
		return a, b, "actor"
	}
	if !actionMeaning(before, quoteA) || !actionMeaning(after, quoteB) {
		return a, b, "meaning"
	}
	left, right := a, b
	if b.Start < a.Start {
		left, right = b, a
	}
	order := relation(anchor[:left.Start], anchor[left.End:right.Start], anchor[right.End:], left == b)
	if order.Status != "supported" {
		return a, b, order.Reason
	}
	return a, b, "candidate"
}
