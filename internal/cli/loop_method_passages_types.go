package cli

// IDs and inclusive physical line numbers are one-based within a single source digest.
// Text stays local to analysis and must never enter the CLI report.
type passageUnit struct {
	ID    int    `json:"id"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Kind  string `json:"kind"`
	Text  string `json:"-"`
}
