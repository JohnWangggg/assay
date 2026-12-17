package cli

import (
	"regexp"
	"strings"
)

// This is a conservative reading of an already validated quotation, not a
// substitute for the reviewer's judgment or for a tool receipt.
type semanticResult struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

var (
	semanticException   = regexp.MustCompile(`(?i)\b(?:exceptions?|unless|except|only if|not applicable|does not apply|user (?:says|said|announces|claims|declares|reports) (?:that )?(?:the )?(?:task )?(?:is )?(?:done|complete|completion))\b|\buser (?:says|said):|(?:^|[^向对给])用户(?:说|宣布|声称|表示|声明)(?:已|任务)*完成|例外|除外|除非|仅适用|仅限|只适用|不适用`)
	semanticFix         = regexp.MustCompile(`(?i)\b(?:bug[- ]?fix(?:es)?|fix(?:ing)? (?:a |the |any )?(?:bugs?|defects?|regressions?))\b|修复(?:缺陷|错误|问题|故障|漏洞|\s*bug)|修\s*bug|修错|故障修复|缺陷修复`)
	semanticConditional = regexp.MustCompile(`(?i)\b(?:unless|if|except|optional|might|may|could|only when|only for|only in|provided|would|hypothetical|imagine|consider|plan to|think about|planning|bad practice|anti-pattern|sometimes|example|counterexample|instead|suppose|avoid|when (?:working|using|deploying|releasing))\b|如果|仅限|只有|除非|可选|举例|反例|例如|可能|建议不要|条件是|仅当|视情况|仅在|只适用|只在|只有|只对|假设|反面|错误示范|不一定|计划|心里|想象|设想|信心|[?？]`)
	semanticNegative    = regexp.MustCompile(`(?i)\b(?:do not|does not|must not|never|don[’']t|doesn[’']t|can[’']t|cannot|should not|need not|needn[’']t|no need to|not necessary to|not required to)\b|无需|不必|不用|不需要|不要|禁止|不得|不应|不能|切勿|严禁`)
	semanticForward     = regexp.MustCompile(`(?i)\bbefore\b|\bthen\b|→|->|后|再|才|接着`)
	semanticBackward    = regexp.MustCompile(`(?i)\bafter\b|前`)
)

func methodSemantics(r methodRule, source []byte) semanticResult {
	unknown := func(why string) semanticResult { return semanticResult{"insufficient", why} }
	text := string(source)
	if r.Anchor == "" || strings.Count(text, r.Anchor) != 1 {
		return unknown("ambiguous_anchor")
	}
	pos := strings.Index(text, r.Anchor)
	start := strings.LastIndexByte(text[:pos], '\n') + 1
	line, rest, _ := strings.Cut(text[start:], "\n")
	line = strings.TrimSpace(line)
	next, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
	if semanticException.MatchString(next) || semanticException.MatchString(line) {
		return unknown("qualified_context")
	}
	prev := strings.TrimSpace(text[:start])
	prev = prev[strings.LastIndexByte(prev, '\n')+1:]
	heading := strings.HasSuffix(prev, ":") || strings.HasSuffix(prev, "：") || strings.HasPrefix(prev, "#")
	if semanticConditional.MatchString(prev) || semanticException.MatchString(prev) || (heading && semanticFix.MatchString(prev)) {
		return unknown("qualified_context")
	}
	if strings.Count(text[:pos], "```")%2 != 0 || strings.HasPrefix(line, ">") || semanticConditional.MatchString(line) || strings.ContainsAny(line, ";；") {
		return unknown("qualified_context")
	}
	if semanticFix.MatchString(line) != (r.Scope == "fix_request") {
		return unknown("scope_mismatch")
	}
	if semanticNegative.MatchString(prev) {
		if strings.Contains(prev, "禁止") || strings.HasSuffix(strings.ToLower(prev), "forbidden:") {
			line = "Never " + line
		} else {
			return unknown("qualified_context")
		}
	}
	return semanticOrder(r, line, unknown)
}

func semanticOrder(r methodRule, line string, unknown func(string) semanticResult) semanticResult {
	var positions [2][]int
	for i, event := range []string{r.Before, r.After} {
		rx := semanticActions[event]
		if rx == nil {
			return unknown("unsupported_event")
		}
		hits := rx.FindAllStringIndex(line, 2)
		if len(hits) != 1 {
			return unknown("ambiguous_action")
		}
		p := hits[0]
		if event == "go_non_test_edit" && strings.Contains(line[p[0]:p[1]], "_test.go") && !strings.Contains(line[p[0]:p[1]], "other than") && !strings.Contains(line[p[0]:p[1]], "does not end") {
			return unknown("ambiguous_action")
		}
		positions[i] = p
	}
	a, b := positions[0], positions[1]
	reverse := a[0] > b[0]
	if reverse {
		a, b = b, a
	}
	if a[1] > b[0] || a[0] < strings.Index(line, r.Anchor) || b[1] > strings.Index(line, r.Anchor)+len(r.Anchor) {
		return unknown("incomplete_anchor")
	}
	return relation(line[:a[0]], line[a[1]:b[0]], line[b[1]:], reverse)
}

func relation(prefix, between, suffix string, reverse bool) semanticResult {
	prefix = strings.ToLower(prefix)
	backward := semanticBackward.MatchString(between) || strings.HasSuffix(prefix, "before ")
	forward := semanticForward.MatchString(between) || strings.HasSuffix(prefix, "after ")
	if backward == forward || strings.ContainsAny(between, ".。!?！？") || semanticNegative.MatchString(between+suffix) {
		return semanticResult{"insufficient", "ambiguous_order"}
	}
	if semanticNegative.MatchString(prefix) {
		if reverse == backward {
			return semanticResult{"contradicted", "negated_order"}
		}
		return semanticResult{"insufficient", "negated_alternative"}
	}
	if reverse != backward {
		return semanticResult{"contradicted", "opposite_order"}
	}
	return semanticResult{"supported", "explicit_order"}
}

var semanticActions = map[string]*regexp.Regexp{
	"change":           regexp.MustCompile(`(?i)\b(?:(?:edit|modify|write|change|update|patch)(?:ing|s|ed)? (?:the |a |any |project |source |first )*(?:files?|code|implementation)|(?:file|code|implementation) (?:edit|write|change|patch)|first (?:edit|change))\b|(?:修改|改动|编辑|写入|更改|改|动)(?:项目|源|实现|任意|一个|该)*(?:代码|文件)|文件(?:修改|写入|变更)`),
	"go_test_edit":     regexp.MustCompile(`(?i)(?:touch(?:ing)?|edit(?:ing)?|writ(?:e|ing)|modify(?:ing)?|chang(?:e|ing)|修改|编辑|写入|改)\s*(?:(?:a|an|the|any|one)\s+|一个|该)?\s*(?:go test files?\b|go\s*测试文件|[a-z0-9_/*-]*_test\.go\b)`),
	"go_non_test_edit": regexp.MustCompile(`(?i)(?:touch(?:ing)?|edit(?:ing)?|writ(?:e|ing)|modify(?:ing)?|chang(?:e|ing)|修改|编辑|写入|改)\s*(?:(?:a|an|the|any|one)\s+|一个|该)?\s*(?:non[- ]test go files?\b|go file (?:other than a|whose name does not end in) \*?_test\.go|(?:非测试|其他)的?\s*go\s*文件|[a-z0-9_/-]+\.go\b)`),
	"check_failed":     regexp.MustCompile(`(?i)\b(?:(?:test|build|check|suite)s? (?:must |to |has |is )?(?:fail(?:ed|s|ing)?|failure)|(?:failed|failing) (?:test|build|check|suite)s?)\b|(?:测试|构建|检查)(?:运行|执行|结果|必须|先|未通过)*失败|失败的(?:测试|检查|构建)`),
	"check_passed":     regexp.MustCompile(`(?i)\b(?:(?:test|build|check|suite)s? (?:must |to |has |is |that must |and get it to )?(?:pass(?:ed|es|ing)?|succeed(?:s|ed)?)|(?:successful|passing|passed|green) (?:test|build|check|suite)s?)\b|(?:测试|构建|检查|验证)(?:运行|执行|结果|必须|全部|先|成功|并取得|并让它|并确认|已)*(?:通过|成功)|通过的(?:测试|检查|构建)`),
	"completion":       regexp.MustCompile(`(?i)\b(?:(?:announce|announc|claim|report|declar|declare|say|tell)(?:ing|s|ed)? (?:the |that |task |work |user |fix |is |it )*(?:completion|complete|done|finished|fixed)|completion claim)\b|(?:宣布|声称|宣称|报告|汇报|表示|声明)(?:工作|任务|已经|已|修复)*完成`),
	"correction":       regexp.MustCompile(`(?i)\b(?:user (?:corrects|disputes|rejects|reports (?:a |an )?(?:error|mistake))|user correction)\b|用户(?:明确|提出|指出|反馈|表示|进行)*(?:纠正|纠错|有误|错误|仍然有误|仍有问题|不对)`),
}
