# One thread across several Alma pages

15 December 2026 · Baseline `a89770a` · Separate test-first pilot · [中文参考](../reference.zh.md) · [English reference](../reference.en.md)

## Pilot record

The 100-message limit prevented review of an authorized long development thread. On the unmodified baseline, `go test ./internal/cli -run '^TestAlmaCompletePages$' -count=1 -v` returned a failing assertion. The observer refused a complete fictional 100+1 export with exit code 2. The production edit followed this failure. On the first rerun the command accepted the pages, but decoding into an internal report with an unexported embedded pointer failed. Reading the same public fields into an independent test struct confirmed one session, one verified claim and original positions 100 and 101. The test still checks those positions.

The first failing test started at 10:16 UTC. Its first passing rerun ended at 10:18:55 UTC. This interval includes investigation and a test harness correction. Extra cost compared with ordinary development is unknown. This deliberately test-first case is separate from the [ordinary baseline](2026-12-15-ordinary-baseline.json). Record any same-defect return seven days after first delivery. Follow-up remains pending.

Two original pages totaling 166 messages were piped into both builds in memory. The old build rejected them. The new build accepted the complete chain. A later replay compared the two new entry points using the same workspace and input bytes. Both reported 137 compacted messages and three boundaries. Two older indicators already belong to that prefix. Only 28 rows remain after excluding the prefix and the remaining indicator. Five verification segments had no recognized standalone claim. No comparable repair order was established. No raw thread, identifying information or private file was added to this repository.

## Reproduce without saving conversations

Set `ID` to one authorized thread, `PROJECT` to its exact absolute project directory and `WORKSPACE` to its absolute workspace. Use an installed development binary. This example follows the advertised offsets and passes raw pages through memory. A changed thread may require a fresh export. Never trim the result to make it fit.

```bash
export ID PROJECT WORKSPACE
python3 -B -c '
import json, os, subprocess, sys
pages, offset, size = [], 0, 0
while True:
    raw = subprocess.check_output(["alma", "thread", "messages", os.environ["ID"], "100", "--json", "--offset", str(offset)])
    page = json.loads(raw)
    pages.append(raw)
    size += len(raw)
    if len(pages) > 64 or size > 32 << 20 or page["offset"] != offset:
        raise SystemExit("invalid or oversized export")
    if not page["hasMore"]:
        break
    if page["nextOffset"] != offset + 100 or len(pages) == 64:
        raise SystemExit("bad continuation")
    offset = page["nextOffset"]
sys.stdout.buffer.write(pages[0] if len(pages) == 1 else b"[" + b",".join(pages) + b"]")
' | collider loop observe --source alma --episodes --thread "$ID" --workspace "$WORKSPACE" --project "$PROJECT" --json -
```

For discovery, use the same producer and pipe into `collider learn --discover "$GUIDE" --source alma --thread "$ID" --workspace "$WORKSPACE" --project "$PROJECT" --log - --json`. Alternatively supply the original page files in offset order as positional arguments to `loop observe` or repeat `--log` for discovery. The interactive file picker accepts one JSON file containing the entire ordered page array.
