package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"time"
)

func (a *application) poll(ctx context.Context) error {
	t := time.NewTimer(a.pollInterval)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (a *application) resumeBatch(id string, p object) string {
	hint := "context-dev batches results " + id + " --wait"
	if cursor := stringVal(p["cursor"]); cursor != "" && batchCursor.MatchString(cursor) {
		hint += " --cursor " + cursor
	}
	if a.opts.all {
		hint += " --all --jsonl"
	}
	if a.opts.profile != "" && profileName.MatchString(a.opts.profile) {
		hint += " --profile " + a.opts.profile
	}
	return hint
}

func (a *application) collectBatch(id string) string {
	all := *a
	all.opts.all = true
	return all.resumeBatch(id, object{})
}

func (a *application) waitBatch(ctx context.Context, id string, p object) (string, error) {
	wait, cancel := context.WithTimeout(ctx, a.opts.timeout)
	defer cancel()
	for {
		state, err := a.request(wait, "batchGet", object{}, id)
		if err == nil {
			status := stringVal(state["status"])
			switch status {
			case "completed", "cancelled", "failed":
				return status, nil
			case "pending", "running", "queued", "cancelling":
				err = a.poll(wait)
			default:
				return "", badResponse("status")
			}
		}
		if wait.Err() != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			f := problem(1, "WAIT_TIMEOUT", "The batch is still being checked. Resume by ID without submitting it again.")
			f.NextCommand = a.resumeBatch(id, p)
			f.Retryable = true
			return "", f
		}
		if err != nil {
			return "", err
		}
	}
}

func (a *application) stream(ctx context.Context, w io.Writer, name string, params object, ids []string) error {
	if a.opts.follow {
		return a.follow(ctx, w, name, params, ids)
	}
	var status string
	var e error
	if a.opts.wait {
		status, e = a.waitBatch(ctx, ids[0], params)
		if e != nil {
			return e
		}
	}
	partial := false
	var last object
	err := a.pages(ctx, name, params, ids, a.opts.all, func(page object) error {
		last = page
		if status != "" {
			page["batch_status"] = status
		}
		if status == "failed" || status == "cancelled" {
			page["partial"] = true
		}
		incomplete, err := a.render(w, name, params, page, false)
		partial = partial || incomplete
		return err
	})
	if err != nil {
		return err
	}
	if partial {
		return partialFailure(last)
	}
	return nil
}

// Log pages use numerical offsets. Monitor and batch feeds return opaque cursors.
func (a *application) pages(ctx context.Context, name string, p object, ids []string, all bool, visit func(object) error) (err error) {
	query := maps.Clone(p)
	// Only advance after an entire page has been written. If interrupted
	// mid-page, replay that page instead of skipping unfinished records.
	if name == "batchResults" && all {
		defer func() {
			cursor := stringVal(query["cursor"])
			if err == nil || !batchCursor.MatchString(cursor) {
				return
			}
			var f *failure
			if ctx.Err() != nil {
				f = problem(130, "INTERRUPTED", "Download interrupted. Resume from the last complete page.")
			} else if !errors.As(err, &f) {
				f = problem(1, "ERROR", err.Error())
			}
			f.ResumeCursor = cursor
			if f.NextCommand == "" {
				f.NextCommand = a.resumeBatch(ids[0], query)
			}
			err = f
		}()
	}
	seen := map[string]bool{stringVal(p["cursor"]): true}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := validate(name, query); err != nil {
			return err
		}
		data, err := a.request(ctx, name, query, ids...)
		if err != nil {
			return err
		}
		if e := visit(data); e != nil {
			return e
		}
		if !all || data["has_more"] != true {
			return nil
		}
		if name == "logs" {
			page := intField(query, "page", 1)
			if page >= 1000 {
				return problem(5, "PAGE_LIMIT", "The request log window is too large. Narrow it with --since or filters.")
			}
			query["page"] = page + 1
		} else {
			cursor := stringVal(data["next_cursor"])
			if cursor == "" || seen[cursor] || name == "batchResults" && !batchCursor.MatchString(cursor) {
				return badResponse("next_cursor")
			}
			seen[cursor] = true
			query["cursor"] = cursor
		}
	}
}

// Freeze the upper boundary while paging newest-first. Re-read a short
// overlap to pick up events that became visible after the previous poll.
func (a *application) follow(ctx context.Context, w io.Writer, name string, p object, ids []string) error {
	from, to, key, stamp := "since", "until", "id", "detected_at"
	if name == "logs" {
		from, to, key, stamp = "from", "to", "request_id", "timestamp"
	}
	start, _ := time.Parse(time.RFC3339Nano, stringVal(p[from]))
	seen := map[string]time.Time{}
	first := true
	for {
		end := a.now().UTC()
		q := maps.Clone(p)
		if !start.IsZero() {
			q[from] = start.Format(time.RFC3339Nano)
		}
		q[to] = end.Format(time.RFC3339Nano)
		if err := a.pages(ctx, name, q, ids, !first || p[from] != nil, func(page object) error {
			rows, ok := page["data"].([]any)
			if !ok {
				return badResponse("data")
			}
			fresh := make([]any, 0, len(rows))
			for _, raw := range rows {
				row := obj(raw)
				id := stringVal(row[key])
				at, err := time.Parse(time.RFC3339Nano, stringVal(row[stamp]))
				if id == "" || err != nil {
					return badResponse(fmt.Sprintf("%s or %s", key, stamp))
				}
				if _, duplicate := seen[id]; duplicate {
					continue
				}
				seen[id] = at
				fresh = append(fresh, row)
			}
			if first && p[from] == nil && page["has_more"] == true && len(rows) > 0 {
				// Tail a page by default instead of replaying old history on the next tick.
				oldest := seen[stringVal(obj(rows[len(rows)-1])[key])]
				if oldest.After(start) {
					start = oldest
				}
			}
			if len(fresh) == 0 {
				return nil
			}
			page["data"] = fresh
			_, err := a.render(w, name, p, page, false)
			return err
		}); err != nil {
			return err
		}
		first = false
		if next := end.Add(-time.Minute); next.After(start) {
			start = next
		}
		for id, at := range seen {
			if at.Before(start) {
				delete(seen, id)
			}
		}
		if err := a.poll(ctx); err != nil {
			return err
		}
	}
}
