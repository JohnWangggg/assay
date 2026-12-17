package cli

import (
	"regexp"
	"strings"
)

// Physical lines are one-based and inclusive. Only the supplied index can
// confer an evidence ID. Never include even a snippet of the source here.
type documentRole struct {
	Start  int    `json:"start"`
	End    int    `json:"end"`
	UnitID int    `json:"unit_id"`
	Region string `json:"region"`
	Role   string `json:"role"`
}

// Like indexPassages, this is a local annotation pass. Callers retain the
// safeMethodDocument gate before using a document in the method workflow.
func documentRoles(source []byte, units []passageUnit) []documentRole {
	lines := strings.Split(strings.ReplaceAll(string(source), "\r\n", "\n"), "\n")
	regions := make([]string, len(lines))
	indexPassagesWithOmissions(source, func(n int, region, _ string) {
		regions[n-1] = region
	})
	var out []documentRole
	var sections [6]string
	var example string
	var description bool
	for i, line := range lines {
		s := strings.TrimSpace(line)
		if s == "" {
			example = ""
			continue
		}
		n := i + 1
		for len(units) > 0 && units[0].End < n {
			units = units[1:]
		}
		r := documentRole{n, n, 0, regions[i], "unknown"}
		// The omission callback excludes the opening delimiter and dividers.
		if len(out) == 0 && strings.HasPrefix(s, "---") {
			r.Region = "frontmatter"
		} else if r.Region == "" && s == "---" {
			r.Region = "separator"
		}
		s = strings.ToLower(s)
		switch r.Region {
		case "frontmatter":
			r.Role = "metadata"
			if line == strings.TrimLeft(line, " \t") {
				description = strings.HasPrefix(s, "description:")
				s = strings.TrimSpace(strings.TrimPrefix(s, "description:"))
			}
			if description && (roleInvocation.MatchString(strings.Trim(s, `"'`)) || descriptionUse.MatchString(s)) {
				r.Role = "trigger"
			}
		case "":
			r.Region = "body"
			if len(units) > 0 && units[0].Start <= n {
				r.UnitID = units[0].ID
			}
			if passageHeading.MatchString(s) {
				level := len(s) - len(strings.TrimLeft(s, "#"))
				clear(sections[level-1:])
				sections[level-1] = roleLabel(strings.Trim(s, "# *\t_"))
				example = ""
				r.Role = "heading"
			} else {
				r.Role, example = bodyLineRole(s, sections, example)
			}
		}
		out = append(out, r)
	}
	return out
}

// A description can mention when to open a guide without imposing a
// precondition on any particular action in its body.
var descriptionUse = regexp.MustCompile(`(?:^|[.!?;:。！？；：]\s*)["']?(?:when\b|(?:use|follow|consult|open|apply|invoke|load|choose|reach for|turn to)\b.*\b(?:when|for|before|after|if)\b)|(?:时|前|后)[，,]?\s*(?:请)?(?:用|使用|参照|查阅|打开|调用|按|采用)|(?:适用于|用这|使用本|调用本|请使用|使用此)`)

var (
	roleInvocation = regexp.MustCompile(`(?:^|[.!?;:。！？；：]\s*)(?:use (?:when|for)\b|用于|适用场景|当.+时使用)`)
	roleNegative   = regexp.MustCompile(`^(?:counterexamples?|(?:bad|negative) examples?|anti[- ]?patterns?|wrong|bad|what not to do)\b|^(?:反例|反面示例|错误示范|错误示例|反模式)`)
	rolePositive   = regexp.MustCompile(`^(?:(?:good |positive )?examples?|for example|good)\b|^e\.g\.|^(?:示例|正面示例|正例|举例|例如|正确示范|正确示例)`)
	roleScenario   = regexp.MustCompile(`^(?:when to use|(?:usage )?scenarios?|triggers?)\b|^(?:场景|使用场景|何时使用|触发条件)`)
	roleReason     = regexp.MustCompile(`^(?:why|description|rationale|because|explanation|background|reason)\b|^(?:为什么|原理|说明|原因|因为|背景)`)
	roleCondition  = regexp.MustCompile(`\b(?:if|when|only|provided)\b|^(?:conditions?|prerequisites?|scope|applies to)\b|^(?:条件|若|当.+时|适用范围)|如果|仅当|仅限|只有`)
	rolePrinciple  = regexp.MustCompile(`^(?:principles?|rules?|always|never|do not|must|you must)\b|^(?:原则|规则|始终|必须|不得|禁止)`)
	roleCommand    = regexp.MustCompile(`^(?:run|write|check|verify|record|edit|create|first|then|next|finally|step \d+)\b|^(?:先|首先|然后|接着|最后|执行|运行|检查|验证|记录|第.+步)`)
	roleNumbered   = regexp.MustCompile(`^[0-9]+[.)、](?:\s+\S|\p{Han})`)
	roleUncertain  = regexp.MustCompile("^`" + `|\b(?:maybe|may|might|could|perhaps|possibly|would)\b|可能|也许|[?？]`)
	roleOrdered    = regexp.MustCompile(`\b(?:before|after|then)\b|→|->|之后|之前|后再|再|前先`)
)

func roleLabel(s string) string {
	switch {
	case roleNegative.MatchString(s):
		return "counterexample"
	case rolePositive.MatchString(s):
		return "example"
	case roleScenario.MatchString(s), roleInvocation.MatchString(s):
		return "trigger"
	case roleReason.MatchString(s):
		return "rationale"
	case passageExcept.MatchString(s):
		return "exception"
	case roleCondition.MatchString(s):
		return "condition"
	case rolePrinciple.MatchString(s):
		return "principle"
	}
	return ""
}

func bodyLineRole(line string, sections [6]string, example string) (string, string) {
	s := passageStep.ReplaceAllString(line, "")
	if roleNumbered.MatchString(line) {
		s = strings.TrimLeft(line, "0123456789.)、 \t")
	}
	s = strings.Trim(s, "*_ \t")
	label := roleLabel(s)
	if label == "counterexample" || label == "example" {
		example = label
	} else if (label == "rationale" || label == "trigger") && strings.ContainsAny(s, ":：") {
		example = ""
	}
	// A nested procedure or imperative cannot escape an example section.
	var section string
	for _, parent := range sections {
		if parent == "counterexample" {
			return parent, example
		}
		if parent != "" && section != "example" {
			section = parent
		}
	}
	if example != "" {
		return example, example
	}
	if section == "example" || section == "rationale" || section == "trigger" {
		return section, ""
	}
	if label != "" {
		return label, ""
	}
	if section != "" {
		return section, ""
	}
	if roleUncertain.MatchString(s) {
		return "unknown", ""
	}
	if roleNumbered.MatchString(line) || roleCommand.MatchString(s) || passageAction.MatchString(s) && roleOrdered.MatchString(s) {
		return "step", ""
	}
	return "unknown", ""
}
