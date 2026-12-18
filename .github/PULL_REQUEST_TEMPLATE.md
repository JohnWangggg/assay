## What this changes

<!-- one paragraph: user-visible behavior, linked issue if any -->

## Alignment gate

<!-- Answer honestly before requesting review. See AGENTS.md §4 and docs/NORTH_STAR.md#rejection-tests. -->
- **Roadmap link:** `P<n>` in `docs/ROADMAP.md` (or `Bugfix / Privacy / Hygiene`)
- **Change class:** `[ ] Real-task learning / active P<n> exit` · `[ ] Plumbing / maintenance`
- **If we skip this, what breaks or stays blocked?**
- **Rejected alternative (if any):**
- **Rejection-test check:** `[ ] Checked against docs/NORTH_STAR.md#rejection-tests and latest docs/DECISIONS.md`

## How it was verified

<!-- which of these you ran, plus anything extra: -->
- [ ] `make check` passes (fmt, vet, tests, race, golden eval)
- [ ] `assay eval` (mock) still green — required if touching the collision pipeline
- [ ] verified against real external packs / sanitized real traces (not mocks alone), or N/A for pure hygiene/docs
- [ ] regression test added for a bug fix

## Notes

<!-- invariants you had to think about, follow-ups, anything the reviewer
     should look at first. Never include real session data or secrets. -->
