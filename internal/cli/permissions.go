package cli

import "strings"

type requestedAccess struct {
	usage             bool
	batches, monitors string
}

// An explicit extension keeps the other grants on this profile. Plain login
// resets to the minimal set. A resource can always be downgraded to read.
func (g requestedAccess) scopes(previous string) string {
	scopes := []string{"data:execute", "profile"}
	if g == (requestedAccess{}) {
		return strings.Join(scopes, " ")
	}
	if g.usage || containsScope(previous, "logs:read") {
		scopes = append(scopes, "logs:read")
	}
	for _, resource := range []string{"batches", "monitors"} {
		level := g.batches
		if resource == "monitors" {
			level = g.monitors
		}
		if level == "" {
			if containsScope(previous, resource+":write") {
				level = "write"
			} else if containsScope(previous, resource+":read") {
				level = "read"
			}
		}
		if level != "" {
			scopes = append(scopes, resource+":"+level)
		}
	}
	return strings.Join(scopes, " ")
}

func hasAccess(granted, want string) bool {
	prefix, read := strings.CutSuffix(want, ":read")
	return containsScope(granted, want) || read && containsScope(granted, prefix+":write")
}

func (a *application) loginHint(scope string) string {
	hint := "context-dev login"
	switch scope {
	case "logs:read":
		hint += " --usage"
	case "monitors:read", "monitors:write", "batches:read", "batches:write":
		hint += " --" + strings.Replace(scope, ":", " ", 1)
	}
	if a.opts.profile != "" && profileName.MatchString(a.opts.profile) {
		hint += " --profile " + a.opts.profile
	}
	return hint
}

func permission(name string, p object) string {
	r := routes[name]
	switch {
	case strings.HasPrefix(r.Path, "/org/"):
		return "logs:read"
	case strings.HasPrefix(r.Path, "/monitors"):
		if r.Method == "GET" {
			return "monitors:read"
		}
		return "monitors:write"
	case strings.HasPrefix(r.Path, "/batch/"):
		if r.Method == "GET" {
			return "batches:read"
		}
		return "batches:write"
	case name == "webhooks":
		if p["type"] == "monitor" {
			return "monitors:read"
		}
		return "batches:read"
	case strings.HasPrefix(r.Path, "/webhooks/"), name == "feedback":
		// Only the server knows the owning source of an individual delivery.
		return ""
	default:
		return "data:execute"
	}
}

func (a *application) scopeError(code, scope string) *failure {
	hint := a.loginHint(scope)
	msg := "This operation needs " + scope + ". "
	if scope == "logs:read" {
		msg = "Usage and request logs require logs:read, which grants access to organization request logs. "
	}
	if a.opts.anonymous {
		msg += "Remove --anonymous only if you intend to use an account. "
	}
	f := problem(3, code, msg+"Run "+hint+" or use a scoped API key.")
	f.NextCommand = hint
	f.RequiredPermission = scope
	return f
}

func needsKey(name string, p object) bool {
	return name == "profiles" || name == "scrape" && obj(p["sharedParams"])["profile"] != nil
}

func keyRequired() *failure {
	f := problem(3, "API_KEY_REQUIRED", "Saved website sessions require CONTEXT_DEV_API_KEY. OAuth and anonymous access cannot list or use them.")
	f.NextCommand = "context-dev whoami"
	return f
}
