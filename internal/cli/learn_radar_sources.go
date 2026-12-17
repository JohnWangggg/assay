package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/johnwangggg/assay/internal/config"
	"github.com/johnwangggg/assay/internal/paths"
	"gopkg.in/yaml.v3"
)

// No session enumeration, remote checks or execution of discovered commands.
type radarSource struct {
	name, dir                  string
	configured, enabled, found bool
}

func (g *learnGuideSession) discover() bool {
	sources := radarSources(g.home)
	if sources == nil {
		return false
	}
	g.say("本机数据源 · 仅检查配置、目录和命令是否存在，未读取会话。", "Local sources · Configuration, directory and CLI presence only. No sessions read.")
	for i, s := range sources {
		status := g.pick("未配置", "Not configured")
		if s.configured {
			status = g.pick("已停用", "Disabled")
			if s.enabled {
				status = g.pick("已启用", "Enabled")
			}
		}
		kind := g.pick("目录", "Directory")
		if i >= 2 {
			kind = g.pick("命令", "CLI")
		}
		found := g.pick("未发现", "absent")
		if s.found {
			found = g.pick("可用", "present")
		}
		g.say("%d  %s · %s · %s%s", "%d  %s · %s · %s %s", i+1, s.name, status, kind, found)
	}
	raw := g.ask("选择单个文件进行一次筛选，输入来源编号或回车返回", "Choose a source for one file or Enter to return")
	if raw == "" {
		return true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 4 {
		return false
	}
	return g.readSelected(n, true)
}

func radarSources(home string) []radarSource {
	cfg := config.Default(home).LocalSources
	path := paths.ConfigFile(home)
	_, err := os.Lstat(path)
	configured := !os.IsNotExist(err)
	if configured {
		var local struct {
			Sources config.LocalSources `yaml:"local_sources"`
		}
		raw := readObservation(path, 1<<20)
		if len(raw) == 0 || yaml.Unmarshal(raw, &local) != nil {
			return nil
		}
		cfg = local.Sources
	}
	sources := []radarSource{
		{name: "Claude Code", dir: config.ExpandPath(cfg.ClaudeCode.LogsDir), configured: configured && cfg.ClaudeCode.LogsDir != "", enabled: cfg.ClaudeCode.Enabled},
		{name: "OMP", dir: config.ExpandPath(cfg.Omp.Dir), configured: configured && cfg.Omp.Dir != "", enabled: cfg.Omp.Enabled},
		{name: "Nowledge Mem", configured: configured && cfg.NowledgeMem.MCPURL != "", enabled: cfg.NowledgeMem.Enabled},
		{name: "Alma"},
	}
	for i := range sources {
		s := &sources[i]
		if i < 2 {
			if filepath.IsAbs(s.dir) && filepath.Clean(s.dir) == s.dir && filepath.Dir(s.dir) != s.dir {
				info, err := os.Lstat(s.dir)
				s.found = err == nil && info.IsDir()
			}
		} else {
			_, err := exec.LookPath([]string{"nmem", "alma"}[i-2])
			s.found = err == nil
		}
	}
	return sources
}
