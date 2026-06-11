package report

import (
	"fmt"
	"io"

	"github.com/dangnhatphi001/deskforge/internal/diag"
)

func WriteMarkdownChecks(w io.Writer, title string, checks []diag.CheckResult) {
	fmt.Fprintf(w, "## %s\n\n", title)
	for _, check := range checks {
		fmt.Fprintf(w, "- **%s**: `%s` - %s\n", check.Title, check.Severity, check.Message)
	}
}
