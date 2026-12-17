package cli

import (
	strict "encoding/json/v2"
	"strings"
)

// skillSignal describes one visible part. It cannot establish full injection,
// skill version, or any effect on subsequent work.
func skillSignal(p almaPart, name, file, workspace string) string {
	if p.Hidden || p.Visible != nil && !*p.Visible {
		return ""
	}
	available := p.State == "output-available" && !p.Truncated
	switch p.Type {
	case "tool-Skill":
		var in struct {
			Skill string `json:"skill"`
		}
		if name == "" || strict.Unmarshal(p.Input, &in) != nil || in.Skill != name {
			return ""
		}
		var output string
		if !available || !skillIntact(p.Input) || strict.Unmarshal(p.Output, &output) != nil {
			return "attempt"
		}
		header, body, ok := strings.Cut(output, "\n")
		if !ok || strings.TrimSuffix(header, "\r") != "# Skill: "+name || !skillText(body) {
			return "attempt"
		}
		return "invoked"
	case "tool-Bash":
		// Literal mention only. Do not expand shell variables or execute commands.
		var in struct {
			Command string `json:"command"`
		}
		if strict.Unmarshal(p.Input, &in) != nil {
			return ""
		}
		if mentionsSkillPath(in.Command, file) {
			return "path_mention"
		}
		const cache = ".assay/cache/fetched/"
		for _, chunk := range strings.Split(in.Command, cache)[1:] {
			pack, rest, ok := strings.Cut(chunk, "/")
			if ok && methodCommunity.MatchString(pack) && strings.HasPrefix(rest, name+"/SKILL.md") && mentionsSkillPath(rest, name+"/SKILL.md") {
				return "cache_mention"
			}
		}
	case "tool-Read":
		var in struct {
			Path string `json:"file_path"`
		}
		if !isCrossAbs(file) || strict.Unmarshal(p.Input, &in) != nil || almaFile(in.Path, workspace) != file {
			return ""
		}
		var out struct {
			Type    string `json:"type"`
			Content string `json:"content"`
			IsImage bool   `json:"isImage"`
			MIME    string `json:"mimeType"`
			Image   bool   `json:"is_image"`
			Media   string `json:"mime_type"`
		}
		if !available || !skillIntact(p.Input) || !skillIntact(p.Output) || strict.Unmarshal(p.Output, &out) != nil ||
			out.Type != "" && out.Type != "text" || out.IsImage || out.Image || strings.HasPrefix(strings.ToLower(out.Media), "image/") || strings.HasPrefix(strings.ToLower(out.MIME), "image/") || !skillText(out.Content) {
			return "read_attempt"
		}
		return "read"
	}
	return ""
}

func mentionsSkillPath(cmd, file string) bool {
	if file == "" {
		return false
	}
	const bounds = " \t\r\n\"'()<>|&;="
	for {
		left, right, ok := strings.Cut(cmd, file)
		if !ok {
			return false
		}
		if (left == "" || strings.IndexByte(bounds, left[len(left)-1]) >= 0) && (right == "" || strings.IndexByte(bounds, right[0]) >= 0) {
			return true
		}
		cmd = right
	}
}

func skillIntact(raw []byte) bool {
	var flags struct {
		Truncated       bool   `json:"truncated"`
		SourceTruncated bool   `json:"sourceTextTruncated"`
		OutputTruncated bool   `json:"outputTruncated"`
		StdoutTruncated bool   `json:"stdoutTruncated"`
		StderrTruncated bool   `json:"stderrTruncated"`
		IsError         bool   `json:"isError"`
		Error           any    `json:"error"`
		ErrorText       string `json:"errorText"`
	}
	return strict.Unmarshal(raw, &flags) == nil && !flags.Truncated && !flags.SourceTruncated &&
		!flags.OutputTruncated && !flags.StdoutTruncated && !flags.StderrTruncated &&
		!flags.IsError && flags.Error == nil && flags.ErrorText == ""
}

func skillText(text string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	return text != "" && !strings.HasPrefix(text, "error:") && !strings.Contains(text, "[output truncated]") &&
		!strings.Contains(text, "[truncated]") && !strings.Contains(text, "alma compacted")
}
