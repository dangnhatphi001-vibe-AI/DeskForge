package report

import (
	"fmt"
	"io"

	"github.com/dangnhatphi001/deskforge/internal/diag"
)

func WriteChecks(w io.Writer, checks []diag.CheckResult) {
	for _, check := range checks {
		fmt.Fprintf(w, "- %s: %s - %s\n", check.Title, check.Severity, check.Message)
	}
}
