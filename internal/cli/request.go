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
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/spf13/cobra"
)

//go:embed contract.json
var contract []byte

type route struct{ Method, Path string }

// Both the client and the OpenAPI projector read this hand-maintained list.
// A contract sync can change validation but never the destination of a token.
//
//go:embed routes.json
var approvedRoutes []byte
var routes = func() map[string]route {
	var r map[string]route
	if err := json.Unmarshal(approvedRoutes, &r); err != nil {
		panic(err)
	}
	return r
}()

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
	if swarm := obj(data["swarm"]); swarm != nil && (name == "search" || name == "scrape") {
		if data["zdr"] == "enabled" {
			return invalid("Swarm mode is incompatible with zero data retention")
		}
		if obj(data["sharedParams"])["actions"] != nil {
			return invalid("Swarm scrapes cannot run browser steps. Remove --swarm or --action")
		}
		if strings.TrimSpace(stringVal(swarm["id"])) == "" {
			return invalid("Provide a non-empty swarm ID")
		}
	}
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
		return invalid("Invalid %s for %s. Check the flags or run context-dev schema %s.", path, name, schemaCommand(name))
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

func (a *application) runData(ctx context.Context, name string, params object, urls bool, ids ...string) error {
	r, err := bind(name, ids)
	if err != nil {
		return err
	}
	if err = validate(name, params); err != nil {
		return err
	}
	if r.Method == "GET" || name == "parse" {
		if _, err = queryString(params); err != nil {
			return err
		}
	}
	cost := estimate(name, params)
	if a.opts.anonymous && keyless(name, params) {
		cost = price{}
	}
	if a.opts.dryRun {
		preview := object{"method": r.Method, "path": r.Path, "params": redact(params), "anonymous_allowed": keyless(name, params)}
		if scope := permission(name, params); scope != "" {
			preview["scope"] = scope
		}
		if needsKey(name, params) {
			preview["api_key_required"] = true
		}
		if file := a.opts.upload; file != nil {
			info := object{"name": file.name}
			if file.size > 0 {
				info["bytes"] = file.size
			}
			preview["file"] = info
		}
		if a.opts.idempotencyKey != "" {
			preview["headers"] = object{"Idempotency-Key": a.opts.idempotencyKey}
		}
		cost.preview(preview, a.opts)
		return json.NewEncoder(a.out).Encode(preview)
	}
	if a.opts.budgetSet && !keyless(name, params) {
		if err = cost.check(a.opts.maxCredits); err != nil {
			return err
		}
	}
	if needsConfirmation(name) && !a.opts.yes && !a.confirm(confirmation(name, params, cost, ids)) {
		return invalid("Action not confirmed. Review --dry-run and pass --yes to proceed")
	}
	return a.withOutput(func(w io.Writer) error {
		if a.opts.follow || a.opts.wait || a.opts.all {
			return a.stream(ctx, w, name, params, ids)
		}
		result, err := a.request(ctx, name, params, ids...)
		if err != nil {
			return err
		}
		if err = a.collectSecret(name, result); err != nil {
			return err
		}
		partial, err := a.render(w, name, params, result, urls)
		if err != nil {
			return err
		}
		if partial {
			return partialFailure(result)
		}
		return nil
	})
}

func partialFailure(result object) error {
	return &failure{Status: 5, Code: "PARTIAL_RESULT", Message: "Some results are incomplete. Review the returned data and errors before retrying.", RequestID: stringVal(result["request_id"])}
}

var skippableKeylessScrapeFormats = [...]string{"screenshot", "images", "bytes", "json", "highlights", "product", "transcript"}

func mixedScrape(formats object) bool {
	basic := formats["markdown"] == true || formats["html"] == true || formats["parse"] == true
	if !basic {
		return false
	}
	for _, name := range skippableKeylessScrapeFormats {
		if formats[name] == true {
			return true
		}
	}
	return false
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
		formats := obj(p["formats"])
		partial := p["allowPartialFormats"] == true && mixedScrape(formats)
		for k, v := range formats {
			if v != true {
				continue
			}
			switch k {
			case "html", "markdown", "parse":
			default:
				if !partial || !slices.Contains(skippableKeylessScrapeFormats[:], k) {
					return false
				}
			}
		}
		for k := range p {
			switch k {
			case "url", "formats", "timeoutOpts", "tags", "allowPartialFormats":
			case "screenshotParams", "imageParams", "jsonParams", "highlightsParams", "productParams":
				name := strings.TrimSuffix(k, "Params")
				if name == "image" {
					name = "images"
				}
				if !partial || formats[name] != true {
					return false
				}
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

// A key meant for another server must not be sent to the public API.
func (a *application) customBase() bool {
	base := os.Getenv("CONTEXT_DEV_BASE_URL")
	return base != "" && strings.TrimRight(base, "/") != a.api
}

func (a *application) request(ctx context.Context, name string, p object, ids ...string) (object, error) {
	r, err := bind(name, ids)
	if err != nil {
		return nil, err
	}
	if a.customBase() {
		return nil, invalid("A custom CONTEXT_DEV_BASE_URL is set. Unset it before using the public API.")
	}
	if needsKey(name, p) && (a.opts.anonymous || a.opts.profile != "" || strings.TrimSpace(os.Getenv("CONTEXT_DEV_API_KEY")) == "") {
		return nil, keyRequired()
	}
	scope := permission(name, p)
	cred, e := a.credential(ctx, false, "")
	if e != nil {
		var f *failure
		if scope != "" && errors.As(e, &f) && f.Code == "AUTH_REQUIRED" {
			return nil, a.scopeError(f.Code, scope)
		}
		return nil, e
	}
	if name == "scrape" && cred.Token != "" && a.opts.max > 0 {
		fm := obj(p["formats"])
		if fm["screenshot"] == true || fm["bytes"] == true {
			return nil, invalid(binaryLimitMessage)
		}
	}
	for attempt := 0; attempt < 2; attempt++ {
		if needsKey(name, p) && cred.Source != "environment" {
			return nil, keyRequired()
		}
		if cred.Token == "" && !keyless(name, p) {
			if scope == "" {
				return nil, signIn("This operation requires an account.")
			}
			return nil, a.scopeError("AUTH_REQUIRED", scope)
		}
		if cred.Source == "oauth" && scope != "" && !hasAccess(cred.Scope, scope) {
			return nil, a.scopeError("INSUFFICIENT_SCOPE", scope)
		}
		if cred.Token != "" && a.opts.budgetSet {
			if err := estimate(name, p).check(a.opts.maxCredits); err != nil {
				return nil, err
			}
		}
		if name == "parse" && a.opts.upload != nil {
			if err := a.opts.upload.load(ctx); err != nil {
				return nil, err
			}
		}
		data, status, err := a.send(ctx, r, p, cred.Token)
		if status == http.StatusConflict && name == "batchResults" {
			var f *failure
			if errors.As(err, &f) && f.Code == "BATCH_NOT_COMPLETED" {
				f.NextCommand = a.resumeBatch(ids[0], p)
				f.Retryable = true
			}
		}
		if status == 403 && cred.Source == "oauth" {
			var f *failure
			if errors.As(err, &f) && f.RequiredPermission != "" && !hasAccess(cred.Scope, f.RequiredPermission) {
				denied := a.scopeError(f.Code, f.RequiredPermission)
				denied.RequestID = f.RequestID
				return nil, denied
			}
		}
		if status != 401 || cred.Source != "oauth" || attempt != 0 {
			return data, err
		}
		// Only retry a rejected login. A timeout could already have billed the request.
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

func (a *application) send(ctx context.Context, r route, p object, token string) (object, int, error) {
	ctx, cancel := context.WithTimeout(ctx, a.opts.timeout)
	defer cancel()
	endpoint := a.api + r.Path
	var body io.Reader
	contentType := "application/json"
	if r.Method == "GET" || r.Path == "/parse" {
		q, e := queryString(p)
		if e != nil {
			return nil, 0, e
		}
		if q != "" {
			endpoint += "?" + q
		}
		if r.Path == "/parse" {
			if a.opts.upload == nil || a.opts.upload.body == nil {
				return nil, 0, invalid("Choose a file to parse")
			}
			body = bytes.NewReader(a.opts.upload.body)
			contentType = "application/octet-stream"
		}
	} else if r.Method != "DELETE" && (len(p) > 0 || strings.HasSuffix(r.Path, "/retry")) {
		raw, e := json.Marshal(p)
		if e != nil {
			return nil, 0, e
		}
		body = bytes.NewReader(raw)
	}
	req, e := http.NewRequestWithContext(ctx, r.Method, endpoint, body)
	if e != nil {
		return nil, 0, e
	}
	req.Header.Set("Accept", "application/json")
	if a.opts.idempotencyKey != "" && r.Method == "POST" && (r.Path == "/batch/submit" || strings.HasSuffix(r.Path, "/retry")) {
		req.Header.Set("Idempotency-Key", a.opts.idempotencyKey)
	}
	a.setClientHeaders(req.Header, token != "")
	if body != nil {
		req.Header.Set("Content-Type", contentType)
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
			switch need := stringVal(v["required_permission"]); need {
			case "monitors:read", "monitors:write", "batches:read", "batches:write", "data:execute", "logs:read":
				f.RequiredPermission = need
				f.NextCommand = "context-dev whoami"
			}
			if v["error_code"] == "PAID_PLAN_REQUIRED" {
				f.Code = "PAID_PLAN_REQUIRED"
				f.Message = "This option needs pay as you go or a subscription."
				f.NextCommand = "context-dev usage"
			}
			if f.NextCommand == "" {
				f.NextCommand = "context-dev whoami"
			}
		case 409:
			if v["error_code"] == "BATCH_NOT_COMPLETED" {
				f.Code = "BATCH_NOT_COMPLETED"
				f.Message = "The batch is still running. Check progress or wait for the existing batch."
			}
		case 402:
			f.Status = 4
			f.Code = "CREDITS_EXHAUSTED"
			f.Message = "Check your balance with context-dev usage."
		case 429:
			f.Status = 4
			f.Code = "RATE_LIMITED"
			f.Retry = resp.Header.Get("Retry-After")
			f.Retryable = true
			f.Message = "Rate limit reached. Wait before retrying."
			if token == "" && v["error_code"] == "KEYLESS_LIMIT_REACHED" {
				f.APIErrorCode = "KEYLESS_LIMIT_REACHED"
				f.Retryable = false
				seconds, _ := strconv.Atoi(f.Retry)
				f.ErrorData = &keylessLimit{RetryAfterSeconds: seconds, SharedAcross: []string{"rest", "cli", "sdk", "mcp", "reader", "search"}}
				f.Message = "Search and scrape share a daily keyless quota across all Context.dev interfaces. Stop until 00:00 UTC."
			}
			if token == "" && !a.opts.anonymous && a.clientID != "" {
				f.NextCommand = a.loginHint("")
			}
		}
		if status >= 500 && r.Method == "GET" {
			f.Retryable = true
		}
		if status == http.StatusServiceUnavailable && r.Path == "/parse" {
			// Parsing is at capacity. Nothing was read or billed.
			f.Retry = resp.Header.Get("Retry-After")
			f.Retryable = true
		}
		if v["error_code"] == "PDF_IMAGES_ONLY" {
			f.Code = "OCR_REQUIRED"
			f.Message = "This PDF has no text, only scanned pages. Add --ocr to read them for 1 extra credit per page."
		}
		if status == 422 && v["error_code"] == "PROFILE_SESSION_EXPIRED" {
			f.Code = "PROFILE_SESSION_EXPIRED"
			f.NextCommand = "context-dev browser profiles"
		}
		if msg := stringVal(v["message"]); f.APIErrorCode == "" && f.Code != "OCR_REQUIRED" && msg != "" && len(msg) <= 800 && (token == "" || !strings.Contains(msg, token)) {
			f.Message += " " + clean(msg)
		}
		return nil, status, f
	}
	if err != nil || v == nil {
		return nil, status, problem(1, "INVALID_RESPONSE", "Expected a JSON object from Context.dev.")
	}
	if r.Path == "/web/scrape" && resp.Header.Get("X-Context-Swarm-Reused") == "true" && v["swarm"] == nil {
		swarm := object{"id": obj(p["swarm"])["id"], "reused": true}
		if saved, err := strconv.Atoi(resp.Header.Get("X-Context-Swarm-Credits-Saved")); err == nil {
			swarm["credits_saved"] = saved
		}
		v["swarm"] = swarm
	}
	return v, status, nil
}
