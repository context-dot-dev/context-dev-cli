package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/tailscale/hujson"
)

const disabled = "web_search = \"disabled\"\n"

func editTOML(m *entry, b []byte, undo, owned bool) ([]byte, error) {
	var root object
	if toml.Unmarshal(b, &root) != nil {
		return nil, fmt.Errorf("invalid TOML, leaving settings untouched")
	}
	out := bytes.Clone(b)
	if m.Kind == "mcp" {
		args := `"mcp"`
		if m.MCPAuth != "" {
			args += ", " + strconv.Quote(m.MCPAuth)
		}
		codexMCP := "[mcp_servers.context-dev]\ncommand = \"context-dev\"\nargs = [" + args + "]\n"
		server := obj(obj(root["mcp_servers"])["context-dev"])
		if owned {
			if bytes.Count(b, []byte(codexMCP)) != 1 || len(server) != 2 {
				return nil, fmt.Errorf("managed MCP entry changed")
			}
			if undo {
				block := codexMCP
				if m.Prior == "newline" && bytes.HasSuffix(b, []byte("\n"+block)) {
					block = "\n" + block
				}
				out = bytes.Replace(b, []byte(block), nil, 1)
			}
		} else if server != nil {
			return nil, fmt.Errorf("existing Context MCP server. Keep it or remove it before setup")
		} else {
			if len(b) > 0 && !bytes.HasSuffix(b, []byte("\n")) {
				out = append(out, '\n')
				m.Prior = "newline"
			}
			out = append(out, codexMCP...)
		}
	} else {
		value, found := root["web_search"]
		if owned && value != "disabled" {
			return nil, fmt.Errorf("web_search changed after setup")
		}
		if !undo && value == "disabled" {
			return b, nil
		}
		if !found {
			return append([]byte(disabled), b...), nil
		}
		if undo && m.Prior == "" {
			if !bytes.HasPrefix(b, []byte(disabled)) {
				return nil, fmt.Errorf("web_search line moved, leaving it unchanged")
			}
			return b[len(disabled):], nil
		}
		var parser unstable.Parser
		parser.Reset(b)
		var replaced bool
		for parser.NextExpression() {
			exp := parser.Expression()
			if exp.Kind == unstable.Table || exp.Kind == unstable.ArrayTable {
				break
			}
			if exp.Kind != unstable.KeyValue {
				continue
			}
			it := exp.Key()
			if !it.Next() || string(it.Node().Data) != "web_search" || it.Next() || exp.Value().Kind != unstable.String {
				continue
			}
			span := exp.Value().Raw
			replacement := "\"disabled\""
			if undo {
				replacement = m.Prior
			} else {
				m.Prior = string(parser.Raw(span))
			}
			out = append(append(bytes.Clone(b[:span.Offset]), replacement...), b[span.Offset+span.Length:]...)
			replaced = true
			break
		}
		if !replaced {
			return nil, fmt.Errorf("cannot safely update web_search")
		}
	}
	var check object
	if toml.Unmarshal(out, &check) != nil {
		return nil, fmt.Errorf("conflicting TOML settings")
	}
	if m.Empty && len(check) == 0 && len(bytes.TrimSpace(out)) == 0 {
		return nil, nil
	}
	return out, nil
}

func editJSON(m *entry, b []byte, undo, owned bool) ([]byte, error) {
	if len(b) == 0 {
		b = []byte("{}")
	}
	tree, e := hujson.Parse(b)
	if e != nil {
		return nil, fmt.Errorf("invalid JSON settings")
	}
	var root object
	normalized, e := hujson.Standardize(bytes.Clone(b))
	if e != nil || json.Unmarshal(normalized, &root) != nil || root == nil {
		return nil, fmt.Errorf("expected a settings object")
	}
	patch := func(op, key string, v any) error {
		raw, e := json.Marshal([]object{{"op": op, "path": key, "value": v}})
		if e != nil {
			return e
		}
		return tree.Patch(raw)
	}
	parent := "mcpServers"
	if m.Client == "opencode" {
		parent = "mcp"
	}
	if m.Kind == "strict" {
		parent = "permissions"
	}
	section := obj(root[parent])
	if section == nil {
		if _, exists := root[parent]; exists || owned {
			return nil, fmt.Errorf("invalid or missing %s settings", parent)
		}
		if e := patch("add", "/"+parent, object{}); e != nil {
			return nil, e
		}
		section = object{}
		m.Added = append(m.Added, parent)
	}
	if m.Kind == "strict" {
		var deny []string
		denyRaw, hasDeny := section["deny"]
		if hasDeny {
			items, ok := denyRaw.([]any)
			if !ok {
				return nil, fmt.Errorf("expected a permissions.deny list")
			}
			for _, v := range items {
				s, ok := v.(string)
				if !ok {
					return nil, fmt.Errorf("invalid deny rule")
				}
				deny = append(deny, s)
			}
		} else if !owned {
			if e := patch("add", "/permissions/deny", []string{}); e != nil {
				return nil, e
			}
			m.Added = append(m.Added, "deny")
		}
		for _, tool := range []string{"WebSearch", "WebFetch"} {
			i := slices.Index(deny, tool)
			if owned && i < 0 {
				return nil, fmt.Errorf("web tool settings changed after setup")
			}
			if undo && slices.Contains(m.Added, tool) {
				if e := patch("remove", "/permissions/deny/"+strconv.Itoa(i), nil); e != nil {
					return nil, e
				}
				deny = slices.Delete(deny, i, i+1)
			} else if !undo && i < 0 {
				if e := patch("add", "/permissions/deny/-", tool); e != nil {
					return nil, e
				}
				m.Added = append(m.Added, tool)
				deny = append(deny, tool)
			}
		}
		if undo && len(deny) == 0 && slices.Contains(m.Added, "deny") {
			if e := patch("remove", "/permissions/deny", nil); e != nil {
				return nil, e
			}
			delete(section, "deny")
		}
	} else {
		args := []any{"mcp"}
		if m.MCPAuth != "" {
			args = append(args, m.MCPAuth)
		}
		target := object{"command": "context-dev", "args": args}
		switch m.Client {
		case "opencode":
			target = object{"type": "local", "command": append([]any{"context-dev"}, args...)}
		case "claude-code":
			target["type"] = "stdio"
		case "copilot":
			target["type"] = "local"
			target["tools"] = []any{"search", "scrape", "enrich"}
		}
		path := "/" + parent + "/context-dev"
		if owned {
			if !reflect.DeepEqual(section["context-dev"], target) {
				return nil, fmt.Errorf("existing MCP configuration was edited")
			}
			if !undo {
				return b, nil
			}
			if e := patch("remove", path, nil); e != nil {
				return nil, e
			}
			delete(section, "context-dev")
		} else {
			if _, found := section["context-dev"]; found {
				return nil, fmt.Errorf("existing Context MCP entry. Keep it or remove it before setup")
			}
			if e := patch("add", path, target); e != nil {
				return nil, e
			}
		}
	}
	if undo && len(section) == 0 && slices.Contains(m.Added, parent) {
		if e := patch("remove", "/"+parent, nil); e != nil {
			return nil, e
		}
	}
	if bytes.Equal(tree.Pack(), b) {
		return b, nil
	}
	out := tree.Pack()
	if m.Empty && undo && strings.TrimSpace(string(out)) == "{}" {
		return nil, nil
	}
	if _, err := hujson.Parse(out); err != nil {
		return nil, fmt.Errorf("could not preserve JSON configuration")
	}
	return out, nil
}
