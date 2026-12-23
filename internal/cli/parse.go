package cli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/spf13/cobra"
)

const maxUpload = 50 << 20

// upload is the one place a local file's bytes enter a request. Only the parse
// command sets it, so no other operation or MCP tool can send a file.
type upload struct {
	name string
	size int64
	open func() (io.ReadCloser, error)
	body []byte
}

var fileTypes = sync.OnceValue(func() []string {
	var spec struct {
		Operations map[string]struct {
			Request struct {
				Properties map[string]struct{ Enum []string }
			}
		}
	}
	if err := json.Unmarshal(contract, &spec); err != nil {
		panic(err)
	}
	return spec.Operations["parse"].Request.Properties["extension"].Enum
})

func fileType(name string) string {
	name = strings.ToLower(name)
	if strings.HasSuffix(name, ".warc.gz") {
		return "warc.gz"
	}
	return strings.TrimPrefix(filepath.Ext(name), ".")
}

func pageRange(raw string) (object, error) {
	first, last, ranged := strings.Cut(raw, "-")
	if !ranged {
		last = first
	}
	pages := object{}
	for _, side := range []struct{ field, value string }{{"start", first}, {"end", last}} {
		if side.value == "" && side.field == "end" {
			continue // 3- reads to the end of the document.
		}
		n, err := strconv.Atoi(side.value)
		if err != nil || n < 1 {
			return nil, invalid("--pages must be a page or range, such as 3, 2-5 or 10-")
		}
		pages[side.field] = n
	}
	if end, ok := pages["end"].(int); ok && end < pages["start"].(int) {
		return nil, invalid("--pages must end at or after its first page")
	}
	return pages, nil
}

func (a *application) openUpload(path string) error {
	if path == "-" {
		a.opts.upload = &upload{name: "stdin", open: func() (io.ReadCloser, error) { return io.NopCloser(a.in), nil }}
		return nil
	}
	// Check first. Opening a named pipe would wait for a writer.
	info, err := os.Stat(path)
	if err != nil {
		return invalid("Cannot open the file: %v", err)
	}
	if !info.Mode().IsRegular() {
		return invalid("%s is not a regular file", path)
	}
	a.opts.upload = &upload{name: filepath.Base(path), size: info.Size(), open: func() (io.ReadCloser, error) { return os.Open(path) }}
	if info.Size() == 0 {
		return invalid("%s is empty", path)
	}
	if info.Size() > maxUpload {
		return invalid("%s is larger than the 50 MiB limit", path)
	}
	return nil
}

// load reads the file once, after sign-in and budget checks have passed. A
// refused request never waits for a slow or endless input.
func (u *upload) load(ctx context.Context) error {
	if u.body != nil {
		return nil
	}
	f, err := u.open()
	if err != nil {
		return invalid("Cannot open the file: %v", err)
	}
	defer f.Close()
	body, err := readInput(ctx, f, maxUpload)
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return invalid("%s is empty", u.name)
	}
	u.body, u.size = body, int64(len(body))
	return nil
}

// readInput lets Ctrl-C end a wait for input that hasn't arrived.
func readInput(ctx context.Context, r io.Reader, limit int64) ([]byte, error) {
	type result struct {
		body []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		body, err := readBounded(r, limit)
		done <- result{body, err}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			return nil, invalid("Cannot read the input: %v", r.err)
		}
		return r.body, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (a *application) parse() *cobra.Command {
	var kind, pages string
	var main, images, ocr, force, figures, numbers bool
	var x extras
	c := command("parse FILE", "Convert a local PDF, Office file or image to Markdown", 1, 1, func(c *cobra.Command, args []string) error {
		path := args[0]
		if strings.Contains(path, "://") {
			return invalid("parse uploads a local file. For a public document run context-dev scrape URL")
		}
		if kind == "" {
			kind = fileType(path)
		}
		kind = strings.ToLower(strings.TrimPrefix(kind, "."))
		if !slices.Contains(fileTypes(), kind) {
			if path == "-" || kind == "" {
				return invalid("Pass the file type, such as --type pdf")
			}
			return invalid("Unsupported file type %q. If the name is misleading, pass --type, such as --type pdf", kind)
		}
		p := object{"extension": kind}
		if pages != "" {
			if kind != "pdf" {
				return invalid("--pages only works with PDF files")
			}
			selected, err := pageRange(pages)
			if err != nil {
				return err
			}
			p["pdf"] = selected
		}
		for _, option := range []struct {
			on    bool
			field string
		}{
			{main, "useMainContentOnly"}, {images, "includeImages"}, {ocr, "ocr"},
			{force, "forceOcr"}, {figures, "describeFigures"}, {numbers, "includeNumberedPages"},
		} {
			if option.on {
				p[option.field] = true
			}
		}
		if err := x.apply(p); err != nil {
			return err
		}
		if err := a.openUpload(path); err != nil {
			return err
		}
		return a.runData(c.Context(), "parse", p, false)
	})
	c.Long = c.Short + ".\nUploads the file to Context.dev, up to 50 MiB. For a public URL use context-dev scrape."
	c.Example = "  context-dev parse report.pdf\n  context-dev parse report.pdf --pages 2-5 -o report.md\n  context-dev parse scan.pdf --ocr --pages 1-3 --max-credits 4\n  context-dev parse - --type docx < notes.docx"
	f := c.Flags()
	f.StringVar(&kind, "type", "", "File type when the name doesn't show it, such as pdf, docx, xlsx or png")
	f.StringVar(&pages, "pages", "", "PDF page or range, such as 3, 2-5 or 10-")
	f.BoolVar(&ocr, "ocr", false, "Read scanned pages and text in images (1 extra credit per page)")
	f.BoolVar(&force, "force-ocr", false, "Read every PDF page with OCR when its own text is garbled (1 extra credit per page)")
	f.BoolVar(&figures, "describe-figures", false, "Describe PDF charts and pictures in words (1 extra credit per page with a figure)")
	f.BoolVar(&numbers, "page-numbers", false, "Mark where each PDF page starts")
	f.BoolVar(&main, "main-only", false, "Keep main content of an HTML file")
	f.BoolVar(&images, "images", false, "Include image references in Markdown")
	x.flags(c)
	return dataCommand("parse", c)
}
