// Package output provides formatters that render diff results in various formats.
package output

import (
	"io"

	"github.com/MVidicek/terradiff/internal/diff"
)

// Formatter writes a diff result to the given writer.
type Formatter interface {
	Write(result *diff.DiffResult, w io.Writer) error
}
