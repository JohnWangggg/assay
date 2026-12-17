package cli

import (
	"bytes"
	"context"
	strict "encoding/json/v2"
	"io"
	"os/exec"
	"strconv"
	"time"
)

// Only the explicit @alma choice after READ reaches this adapter. The export
// is data on a separate pipe, never part of the guide's command stream.
func threadPage(ctx context.Context, id string, offset, budget int) []byte {
	cmd := exec.CommandContext(ctx, "alma", "thread", "messages", id, "100", "--json", "--offset", strconv.Itoa(offset))
	stdout, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil
	}
	stop := context.AfterFunc(ctx, func() { _ = stdout.Close() })
	defer stop()
	data, err := io.ReadAll(io.LimitReader(stdout, int64(budget)+1))
	if err != nil || len(data) > budget {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil
	}
	if cmd.Wait() != nil || ctx.Err() != nil {
		return nil
	}
	return data
}

func selectedThread(ctx context.Context, id string, fetch func(context.Context, string, int, int) []byte) []byte {
	if !almaID.MatchString(id) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	const limit = 32 << 20
	var buf bytes.Buffer
	total, offset := 0, 0
	for n := 0; n < 64 && ctx.Err() == nil; n++ {
		budget := limit - buf.Len()
		if budget <= 0 {
			return nil
		}
		raw := fetch(ctx, id, offset, budget)
		if len(raw) == 0 || len(raw) > budget || ctx.Err() != nil {
			return nil
		}
		p, ok := checkedAlmaPage(raw, offset, total)
		if !ok {
			return nil
		}
		for _, msg := range p.Messages {
			var row struct {
				Thread string `json:"threadId"`
			}
			if strict.Unmarshal(msg, &row) != nil || row.Thread != id {
				return nil
			}
		}
		if n == 0 && !*p.More {
			return raw
		}
		if len(raw)+2 > budget {
			return nil
		}
		if n == 0 {
			buf.WriteByte('[')
		} else {
			buf.WriteByte(',')
		}
		buf.Write(raw)
		if !*p.More {
			buf.WriteByte(']')
			return buf.Bytes()
		}
		total, offset = p.Total, offset+len(p.Messages)
	}
	return nil
}
