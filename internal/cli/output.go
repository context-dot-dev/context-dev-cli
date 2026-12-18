package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var credentialKey = strings.NewReplacer("-", "", "_", "")

// Redact credentials before displaying a preview or retained log payload.
// Never run this on ordinary extracted JSON, whose field names belong to users.
func redact(value any) any {
	switch v := value.(type) {
	case object:
		out := object{}
		for k, child := range v {
			lower := strings.ToLower(credentialKey.Replace(k))
			switch lower {
			case "headers", "customproxy", "authorization", "password", "secret", "webhooksecret", "accesstoken", "refreshtoken", "token", "cookie", "cookies", "apikey", "clientsecret", "setcookie", "xapikey", "signingsecret", "bearer", "privatekey":
				out[k] = "[redacted]"
			case "webhook":
				out[k] = redact(child)
				hideDestination(obj(out[k]))
			default:
				out[k] = redact(child)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = redact(e)
		}
		return out
	}
	return value
}

// Reserve the file before incurring a charge or rotating a key. A failed
// stream can have useful records. Keep those and remove empty failures only.
func privateFile(path string, write func(io.Writer) error) (err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() {
		info, statErr := f.Stat()
		if e := f.Close(); e != nil && err == nil {
			err = e
		}
		if err != nil && statErr == nil && info.Size() == 0 {
			if current, e := os.Lstat(path); e == nil && os.SameFile(info, current) {
				_ = os.Remove(path)
			}
		}
	}()
	return write(f)
}
func (a *application) withOutput(write func(io.Writer) error) error {
	if a.opts.secretFile != "" {
		return privateFile(a.opts.secretFile, func(w io.Writer) error {
			a.secretOut = w
			defer func() { a.secretOut = nil }()
			return a.withDataOutput(write)
		})
	}
	return a.withDataOutput(write)
}

func (a *application) withDataOutput(write func(io.Writer) error) error {
	if a.opts.output != "" && a.opts.output != "-" {
		return privateFile(a.opts.output, write)
	}
	return write(a.out)
}

func (a *application) collectSecret(name string, result object) error {
	var secret string
	switch name {
	case "batchSubmit":
		secret = stringVal(result["webhook_secret"])
		delete(result, "webhook_secret")
	case "monitorRotate", "monitorGet", "monitorCreate", "monitorUpdate":
		hook := obj(result["webhook"])
		secret = stringVal(hook["secret"])
		delete(hook, "secret")
	}
	if a.secretOut != nil {
		if secret == "" {
			return &failure{Status: 1, Code: "SECRET_UNAVAILABLE", Message: "The operation succeeded but returned no signing secret. Inspect the resource before retrying.", RequestID: stringVal(result["request_id"])}
		}
		if _, err := fmt.Fprintln(a.secretOut, secret); err != nil {
			return errors.New("operation succeeded but saving the signing secret failed. Check the resource before retrying")
		}
	}
	return nil
}
