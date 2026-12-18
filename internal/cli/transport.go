package cli

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
	batchCursor = regexp.MustCompile("^[0-9]+:[0-9]+$")
	resourceID  = regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_-]{0,199}$")
	requestID   = regexp.MustCompile("(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
	deliveryID  = regexp.MustCompile("^whd_[a-f0-9]{32}$")
)

// Path arguments are never taken from --params or interpolated into query
// strings. Refuse reserved collection paths even when the spec accepts strings.
func bind(name string, ids []string) (route, error) {
	r, ok := routes[name]
	if !ok {
		return route{}, invalid("Unknown operation")
	}
	for _, id := range ids {
		head, rest, ok := strings.Cut(r.Path, "{")
		field, tail, end := strings.Cut(rest, "}")
		if !ok || !end || !resourceID.MatchString(id) {
			return route{}, invalid("Expected a valid resource ID")
		}
		switch field {
		case "request_id":
			if !requestID.MatchString(id) {
				return route{}, invalid("Expected a request UUID")
			}
		case "delivery_id":
			if !deliveryID.MatchString(id) {
				return route{}, invalid("Expected a webhook delivery ID (whd_…)")
			}
		case "batch_id", "monitor_id":
			switch strings.ToLower(id) {
			case "list", "submit", "limits", "runs", "changes", "credit-usage":
				return route{}, invalid("Reserved resource ID")
			}
		}
		r.Path = head + id + tail
	}
	if strings.Contains(r.Path, "{") {
		return route{}, invalid("Missing resource ID")
	}
	return r, nil
}

func queryString(p object) (string, error) {
	q := url.Values{}
	for k, v := range p {
		switch value := v.(type) {
		case string, bool, int, int64, float64:
			q.Set(k, queryValue(value))
		case []string, []any:
			if k != "tags" && k != "policies" && k != "search_by" {
				return "", invalid("Unsupported query list %q", k)
			}
			parts, ok := value.([]string)
			if !ok {
				for _, raw := range value.([]any) {
					parts = append(parts, stringVal(raw))
				}
			}
			for _, s := range parts {
				if s == "" || strings.Contains(s, ",") {
					return "", invalid("Expected non-empty %s without embedded commas", k)
				}
			}
			q.Set(k, strings.Join(parts, ","))
		case object:
			// Never serialize credentials or custom headers into a GET URL.
			if k != "timeoutOpts" {
				return "", invalid("Unsupported query object %q", k)
			}
			for sub, n := range value {
				if sub != "milliseconds" && sub != "behavior" {
					return "", invalid("Unsupported timeout setting")
				}
				q.Set(k+"["+sub+"]", queryValue(n))
			}
		default:
			return "", invalid("Unsupported query field %q", k)
		}
	}
	return q.Encode(), nil
}

// JSON numbers from --params decode as float64. fmt.Sprint would send round
// integers such as 86400000 as 8.64e+07, which an integer field rejects.
func queryValue(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

func schemaCommand(name string) string {
	switch name {
	case "history":
		return "usage history"
	case "profiles":
		return "browser profiles"
	case "allRuns", "monitorRunGet":
		return "monitors runs"
	case "allChanges":
		return "monitors changes"
	case "monitorRotate":
		return "monitors rotate-secret"
	}
	for _, prefix := range []string{"batch", "monitor", "log", "webhook"} {
		if rest, ok := strings.CutPrefix(name, prefix); ok && rest != "" && rest[0] >= 'A' && rest[0] <= 'Z' {
			plural := prefix + "s"
			if prefix == "batch" {
				plural = "batches"
			}
			return plural + " " + strings.ToLower(rest)
		}
	}
	return name
}
