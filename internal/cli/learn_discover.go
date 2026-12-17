package cli

import (
	"slices"

	"github.com/johnwangggg/assay/docs/examples"
	"github.com/spf13/cobra"
)

type discoveryOptions struct {
	enabled, personal                bool
	source, space, thread, workspace string
}

func discoveryDemo() *discoveryReport {
	src, err := examples.Learn.ReadFile("observability-guide.md")
	if err != nil {
		return nil
	}
	data, err := examples.Learn.ReadFile("learn-discover.jsonl")
	if err != nil {
		return nil
	}
	ep := &episodeStream{}
	if id, _ := screenLog(data, "/demo", ep); id == "" {
		return nil
	}
	local := &observationReport{Source: "claude-code", episodeCounts: &episodeCounts{Sessions: 1}}
	ep.publish(local, 1, "demo")
	local.Stats.finish()
	r := discoverOrders(comparePracticeSources([][]byte{src}, []string{"demo"}, nil), local)
	if r != nil {
		r.Demo = true
	}
	return r
}

func (d *discoveryOptions) flags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.BoolVar(&d.personal, "personal", false, "Show a read-only personal review with --discover (text only)")
	f.BoolVar(&d.enabled, "discover", false, "Compare recurring local task orders against explicit external guides, read-only")
	f.StringVar(&d.source, "source", "", "Discovery input: claude-code, omp, mem or alma")
	f.StringVar(&d.space, "space", "", "Exact Mem space for discovery")
	f.StringVar(&d.workspace, "workspace", "", "Alma only: absolute workspace containing the project for relative edit receipts")
	f.StringVar(&d.thread, "thread", "", "Exact Alma thread for discovery")
}

func (d discoveryOptions) selected(cmd *cobra.Command) bool {
	for _, k := range []string{"discover", "personal", "source", "space", "thread", "workspace"} {
		if cmd.Flags().Changed(k) {
			return true
		}
	}
	return false
}

func (d discoveryOptions) run(cmd *cobra.Command, docs []string, o learnOptions, v verifyOptions) *discoveryReport {
	if !d.enabled || cmd.Flags().Changed("personal") && (!d.personal || o.asJSON) {
		return nil
	}
	changed := cmd.Flags().Changed
	keys := []string{"discover", "personal", "home", "lang", "json", "details"}
	if len(docs) > 0 {
		keys = append(keys, "community", "origin", "source", "log", "project", "thread", "workspace", "space", "evidence", "revision", "line", "focus")
	}
	n := 0
	for _, key := range keys {
		if changed(key) {
			n++
		}
	}
	if cmd.Flags().NFlag() != n {
		return nil
	}
	if len(docs) == 0 {
		return discoveryDemo()
	}
	if len(docs) > 64 || slices.Contains(docs, "-") {
		return nil
	}
	external := learnOptions{communities: o.communities, origins: o.origins}.run(docs)
	if external == nil {
		return nil
	}
	if changed("workspace") && (d.source != "alma" || d.workspace == "" || changed("evidence")) {
		return nil
	}
	if changed("evidence") {
		return discoverManual(cmd, docs, external.Comparison, o)
	}
	if changed("revision") || changed("line") || changed("focus") || !isCrossAbs(v.project) || isCrossRoot(v.project) || d.source != "alma" && slices.Contains(v.logs, "-") {
		return nil
	}
	if changed("space") != (d.source == "mem") || changed("thread") != (d.source == "alma") {
		return nil
	}
	input := observeOptions{episodes: true, receipts: d.source == "alma" && !o.asJSON, project: v.project, source: d.source, space: d.space, thread: d.thread, workspace: d.workspace}
	local := observeFiles(v.logs, input, cmd.InOrStdin())
	return discoverOrders(external.Comparison, local)
}
