package cli

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/spf13/cobra"
)

//go:embed contract.json
var contract []byte

type route struct{ method, path string }

// The checked-in spec supplies validation, never the destination of a credentialed request.
var routes = map[string]route{
	"search": {"POST", "/search"}, "scrape": {"POST", "/web/scrape"}, "enrich": {"POST", "/people/enrich"},
	"usage": {"GET", "/org/usage"}, "history": {"GET", "/org/usage/history"},
}

var validators = sync.OnceValues(func() (map[string]*jsonschema.Schema, error) {
	var doc object
	if err := json.Unmarshal(contract, &doc); err != nil {
		return nil, err
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	const base = "urn:context-dev:contract"
	if err := compiler.AddResource(base, doc); err != nil {
		return nil, err
	}
	result := map[string]*jsonschema.Schema{}
	for name := range routes {
		schema, err := compiler.Compile(base + "#/operations/" + name + "/request")
		if err != nil {
			return nil, err
		}
		result[name] = schema
	}
	return result, nil
})

func validate(name string, data object) error {
	schemas, err := validators()
	if err != nil {
		return err
	}
	schema := schemas[name]
	if schema == nil {
		return invalid("Unsupported operation")
	}
	// Normalize Go flag types to JSON types.
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	var normalized object
	if err = json.Unmarshal(raw, &normalized); err != nil {
		return err
	}
	if err = schema.Validate(normalized); err != nil {
		path := "request"
		var detail *jsonschema.ValidationError
		if errors.As(err, &detail) {
			for len(detail.Causes) == 1 {
				detail = detail.Causes[0]
			}
			if len(detail.InstanceLocation) > 0 {
				path = strings.Join(detail.InstanceLocation, ".")
			}
		}
		return invalid("Invalid %s for %s. Check the flags or run context-dev schema %s.", path, name, strings.Replace(name, "history", "usage history", 1))
	}
	return nil
}

func dataCommand(name string, c *cobra.Command) *cobra.Command {
	c.Annotations = map[string]string{"data": "yes", "preview": "yes", "operation": name}
	return c
}

type extras struct {
	params string
	tags   []string
	zdr    bool
}

func (x *extras) paramsFlag(c *cobra.Command) {
	c.Flags().StringVar(&x.params, "params", "", "Additional request fields as a JSON object or @file, validated against the bundled schema")
}

func (x *extras) flags(c *cobra.Command) {
	x.paramsFlag(c)
	f := c.Flags()
	f.StringSliceVar(&x.tags, "tag", nil, "Request labels (repeatable)")
	f.BoolVar(&x.zdr, "zdr", false, "Require zero data retention")
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("content exceeds %d bytes", limit)
	}
	return b, nil
}
func jsonObject(s string) (object, error) {
	b := []byte(s)
	if strings.HasPrefix(s, "@") {
		f, e := os.Open(s[1:])
		if e != nil {
			return nil, invalid("Cannot open JSON file: %v", e)
		}
		defer f.Close()
		b, e = readBounded(f, 1<<20)
		if e != nil {
			return nil, invalid("Cannot read JSON: %v", e)
		}
	}
	var result object
	if len(b) > 1<<20 || json.Unmarshal(b, &result) != nil || result == nil {
		return nil, invalid("Expected a JSON object or @file (up to 1 MiB)")
	}
	return result, nil
}
func mergeFields(dst, src object) error {
	for k, v := range src {
		old, ok := dst[k]
		if !ok {
			dst[k] = v
			continue
		}
		left, lok := old.(object)
		right, rok := v.(object)
		if !lok || !rok {
			return invalid("Provide %q only once, either by flag or --params", k)
		}
		if e := mergeFields(left, right); e != nil {
			return e
		}
	}
	return nil
}
func (x extras) apply(data object) error {
	if len(x.tags) > 0 {
		data["tags"] = x.tags
	}
	if x.zdr {
		data["zdr"] = "enabled"
	}
	if x.params == "" {
		return nil
	}
	more, err := jsonObject(x.params)
	if err != nil {
		return err
	}
	return mergeFields(data, more)
}
func (a *application) input(arg string) (string, error) {
	if arg == "-" {
		b, e := readBounded(a.in, 65536)
		if e != nil {
			return "", invalid("Reading stdin: %v", e)
		}
		arg = string(b)
	}
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return "", invalid("Expected non-empty input")
	}
	return arg, nil
}

func stringVal(v any) string { s, _ := v.(string); return s }
func obj(v any) object       { m, _ := v.(object); return m }

func (a *application) runData(ctx context.Context, name string, params object, urls bool) error {
	if err := validate(name, params); err != nil {
		return err
	}
	r := routes[name]
	if r.method == "GET" {
		for k, v := range params {
			switch v.(type) {
			case string, bool, float64:
			default:
				return invalid("Unsupported query field %q. Expected a string, number or boolean", k)
			}
		}
	}
	if a.opts.dryRun {
		return json.NewEncoder(a.out).Encode(object{"method": r.method, "path": r.path, "params": params, "anonymous_allowed": keyless(name, params)})
	}
	// Reserve a new path before billing. Never overwrite an existing file or symlink.
	var file *os.File
	if a.opts.output != "" && a.opts.output != "-" {
		f, e := os.OpenFile(a.opts.output, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		file = f
		original, err := file.Stat()
		if err != nil {
			file.Close()
			return err
		}
		defer func() {
			if file != nil {
				file.Close()
				if current, err := os.Lstat(a.opts.output); err == nil && os.SameFile(current, original) {
					os.Remove(a.opts.output)
				}
			}
		}()
	}
	result, err := a.request(ctx, name, params)
	if err != nil {
		return err
	}
	out := a.out
	if file != nil {
		out = file
	}
	partial, err := a.render(out, name, params, result, urls)
	if err != nil {
		return err
	}
	if file != nil && partial {
		info, err := file.Stat()
		if err != nil {
			return err
		}
		if info.Size() == 0 {
			return partialFailure(result)
		}
	}
	if file != nil {
		if err := file.Close(); err != nil {
			return err
		}
		file = nil
	}
	if partial {
		return partialFailure(result)
	}
	return nil
}

func partialFailure(result object) error {
	return &failure{Status: 5, Code: "PARTIAL_RESULT", Message: "Some outputs failed. Check the per-format errors before retrying.", RequestID: stringVal(result["request_id"])}
}

func keyless(name string, p object) bool {
	switch name {
	case "search":
		idx := obj(p["index"])
		limit, _ := p["limit"].(int)
		return idx["id"] == "web" && limit > 0 && limit <= 10 &&
			onlyFields(p, "index", "limit", "query", "timeoutOpts", "tags") &&
			onlyFields(idx, "id", "includeDomains", "excludeDomains", "date", "languages")
	case "scrape":
		for k, v := range obj(p["formats"]) {
			if v == true && k != "html" && k != "markdown" && k != "parse" {
				return false
			}
		}
		for k := range p {
			switch k {
			case "url", "formats", "timeoutOpts", "tags":
			case "markdownParams":
				if !onlyFields(obj(p[k]), "includeLinks", "includeImages", "inlineImages", "sourcePreference") {
					return false
				}
			case "maxAgeMs":
				switch n := p[k].(type) {
				case int64:
					if n < 259200000 {
						return false
					}
				case float64:
					if n < 259200000 {
						return false
					}
				default:
					return false
				}
			case "sharedParams":
				shared := obj(p[k])
				parsers := obj(shared["parsers"])
				pdf := obj(parsers["pdf"])
				if !onlyFields(shared, "mainContentOnly", "dismissCookies", "dismissPopups", "settleAnimations", "includeSelectors", "excludeSelectors", "includeFrames", "parsers") ||
					!onlyFields(parsers, "pdf") || !onlyFields(pdf, "startPage", "endPage", "ocr") ||
					shared["dismissCookies"] == false ||
					(shared["includeFrames"] != nil && shared["includeFrames"] != false && shared["includeFrames"] != "auto") ||
					(pdf["ocr"] != nil && pdf["ocr"] != "off") {
					return false
				}
			case "parseParams":
				if obj(p[k])["type"] == "prebuilt" {
					return false
				}
			default:
				return false
			}
		}
		return true
	}
	return false
}

func onlyFields(params object, fields ...string) bool {
	for name := range params {
		if !slices.Contains(fields, name) {
			return false
		}
	}
	return true
}

func (a *application) request(ctx context.Context, name string, p object) (object, error) {
	r, ok := routes[name]
	if !ok {
		return nil, invalid("Unknown operation")
	}
	if os.Getenv("CONTEXT_DEV_BASE_URL") != "" && strings.TrimRight(os.Getenv("CONTEXT_DEV_BASE_URL"), "/") != a.api {
		return nil, invalid("A custom CONTEXT_DEV_BASE_URL is set. Unset it before using the public API.")
	}
	usage := name == "usage" || name == "history"
	cred, e := a.credential(ctx, false, "")
	if e != nil {
		var f *failure
		if usage && errors.As(e, &f) && f.Code == "AUTH_REQUIRED" {
			return nil, a.usageAuth(f.Code)
		}
		return nil, e
	}
	if cred.Token == "" && !keyless(name, p) {
		if usage {
			return nil, a.usageAuth("AUTH_REQUIRED")
		}
		if a.opts.anonymous {
			return nil, problem(3, "AUTH_REQUIRED", "These options require an account. No request was sent. Remove --anonymous only if you intend to use account credits.")
		}
		return nil, signIn("These options require an account.")
	}
	if cred.Source == "oauth" && usage && !containsScope(cred.Scope, "logs:read") {
		return nil, a.usageAuth("INSUFFICIENT_SCOPE")
	}
	for attempt := 0; attempt < 2; attempt++ {
		data, status, err := a.send(ctx, r, p, cred.Token)
		if status != 401 || cred.Source != "oauth" || attempt != 0 {
			return data, err
		}
		// Only a rejected authentication can be retried. A timeout could already have billed the request.
		cred, e = a.credential(ctx, true, cred.Token)
		if e != nil {
			return nil, e
		}
		if cred.Source != "oauth" || cred.Token == "" {
			return nil, signIn("Session expired.")
		}
	}
	return nil, signIn("Session expired.")
}
func (a *application) usageAuth(code string) error {
	hint := "Run context-dev login --usage"
	if a.opts.profile != "" {
		hint += " --profile " + a.opts.profile
	} else {
		hint += " or use a scoped API key"
	}
	if a.opts.anonymous {
		hint = "Remove --anonymous. " + hint
	}
	return problem(3, code, "Usage needs logs:read, which also grants access to request logs. "+hint+".")
}

func (a *application) send(ctx context.Context, r route, p object, token string) (object, int, error) {
	ctx, cancel := context.WithTimeout(ctx, a.opts.timeout)
	defer cancel()
	endpoint := a.api + r.path
	var body io.Reader
	if r.method == "GET" {
		q := url.Values{}
		for k, v := range p {
			q.Set(k, fmt.Sprint(v))
		}
		if len(q) > 0 {
			endpoint += "?" + q.Encode()
		}
	} else {
		raw, e := json.Marshal(p)
		if e != nil {
			return nil, 0, e
		}
		body = bytes.NewReader(raw)
	}
	req, e := http.NewRequestWithContext(ctx, r.method, endpoint, body)
	if e != nil {
		return nil, 0, e
	}
	req.Header.Set("Accept", "application/json")
	// Preserve the API's existing CLI attribution and exclude init/doctor from usage metrics.
	client := "ContextDev/CLI "
	if a.check {
		client = "ContextDev/CLI-Check "
	}
	req.Header.Set("User-Agent", client+a.version)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, e := a.http.Do(req)
	if e != nil {
		if errors.Is(e, context.DeadlineExceeded) {
			return nil, 0, problem(1, "TIMEOUT", "Request timed out. Check usage before retrying.")
		}
		return nil, 0, problem(1, "NETWORK_ERROR", "Cannot reach Context.dev. Check network connectivity and proxy settings.")
	}
	defer resp.Body.Close()
	status := resp.StatusCode
	b, e := readBounded(resp.Body, 96<<20)
	if e != nil {
		return nil, status, e
	}
	var v object
	err := json.Unmarshal(b, &v)
	if status < 200 || status >= 300 {
		f := problem(1, "API_ERROR", fmt.Sprintf("Context.dev returned HTTP %d.", status))
		f.RequestID = stringVal(v["request_id"])
		switch status {
		case 400, 422:
			f.Status = 2
			f.Code = "INVALID_INPUT"
		case 401:
			f.Status = 3
			f.Code = "AUTH_REQUIRED"
			f.Message = "Credentials rejected. Run context-dev login or check CONTEXT_DEV_API_KEY."
		case 403:
			f.Status = 3
			f.Code = "INSUFFICIENT_SCOPE"
			f.Message = "Access denied. Check permissions for this operation."
		case 402:
			f.Status = 4
			f.Code = "CREDITS_EXHAUSTED"
			f.Message = "Check your balance with context-dev usage."
		case 429:
			f.Status = 4
			f.Code = "RATE_LIMITED"
			f.Retry = resp.Header.Get("Retry-After")
			f.Message = "Rate limit reached. Wait before retrying."
		}
		if msg := stringVal(v["message"]); msg != "" && len(msg) <= 800 && (token == "" || !strings.Contains(msg, token)) {
			f.Message += " " + clean(msg)
		}
		return nil, status, f
	}
	if err != nil || v == nil {
		return nil, status, problem(1, "INVALID_RESPONSE", "Expected a JSON object from Context.dev.")
	}
	return v, status, nil
}
