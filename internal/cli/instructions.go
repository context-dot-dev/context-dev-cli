package cli

import (
	_ "embed"
	"strings"

	"github.com/context-dot-dev/context-dev-cli/v2/skills"
	"github.com/spf13/cobra"
)

//go:embed instructions.md
var guide string

func skillParagraph(skill []byte, prefix string) string {
	for line := range strings.SplitSeq(string(skill), "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func (a *application) instructions() *cobra.Command {
	return command("instructions", "Read the offline guide for agents", 0, 0, func(*cobra.Command, []string) error {
		text := strings.NewReplacer(
			"{{budget}}", skillParagraph(skills.Web, "Preview locally with"),
			"{{key}}", skillParagraph(skills.Build, "If it is missing, ask the user"),
			"\r\n", "\n",
		).Replace(strings.TrimSpace(guide))
		return a.report(object{"version": 1, "instructions": text}, text)
	})
}
