// Package examples embeds the fictional fixtures used by collider learn.
package examples

import "embed"

// Learn includes only the named public examples.
//
//go:embed observability-guide.md convergence-team.md applicability-clarify.json observability-clarify.json
//go:embed learn-trial-profile.json learn-trial-receipts.json learn-discover.jsonl
var Learn embed.FS
