package output

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"

	"github.com/MVidicek/terradiff/internal/diff"
)

// TerminalFormatter writes color-coded table output to the terminal.
type TerminalFormatter struct {
	noColor bool
}

// NewTerminalFormatter creates a terminal formatter. If noColor is true,
// ANSI color codes are suppressed.
func NewTerminalFormatter(noColor bool) *TerminalFormatter {
	if noColor {
		color.NoColor = true
	}
	return &TerminalFormatter{noColor: noColor}
}

// Write renders the diff result as a terminal table with color coding.
func (f *TerminalFormatter) Write(result *diff.DiffResult, w io.Writer) error {
	green := color.New(color.FgGreen).SprintFunc()
	red := color.New(color.FgRed).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	cyan := color.New(color.FgCyan).SprintFunc()

	// Print summary header.
	fmt.Fprintf(w, "\n%s\n\n", cyan("Geospatial Diff Summary"))
	fmt.Fprintf(w, "  Source A: %d features\n", result.TotalA)
	fmt.Fprintf(w, "  Source B: %d features\n", result.TotalB)
	fmt.Fprintf(w, "  %s %d added\n", green("+"), result.AddedN)
	fmt.Fprintf(w, "  %s %d removed\n", red("-"), result.RemovedN)
	fmt.Fprintf(w, "  %s %d modified\n", yellow("~"), result.ModifiedN)
	fmt.Fprintf(w, "  %s %d unchanged\n", "=", result.UnchangedN)
	fmt.Fprintln(w)

	if len(result.Changes) == 0 {
		fmt.Fprintln(w, "  No differences found.")
		return nil
	}

	// Render changes table.
	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Status", "ID", "Geometry", "Attribute Changes"})
	table.SetBorder(false)
	table.SetColumnSeparator("│")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetAutoWrapText(false)

	for _, ch := range result.Changes {
		if ch.Type == diff.Unchanged {
			continue
		}

		status := formatStatus(ch.Type, green, red, yellow)
		id := ch.ID
		if id == "" {
			id = "(no id)"
		}

		geomCol := ""
		if ch.GeometryChanged {
			geomCol = yellow("moved")
			if ch.CentroidDistance > 0 {
				geomCol = yellow(fmt.Sprintf("moved %.1fm", ch.CentroidDistance))
			}
		}

		attrCol := formatAttributeChanges(ch.AttributeChanges, red, green)

		table.Append([]string{status, id, geomCol, attrCol})
	}

	table.Render()
	fmt.Fprintln(w)

	// Print detailed attribute changes for modified features.
	hasModified := false
	for _, ch := range result.Changes {
		if ch.Type != diff.Modified || len(ch.AttributeChanges) == 0 {
			continue
		}
		if !hasModified {
			fmt.Fprintf(w, "%s\n\n", cyan("Attribute Changes"))
			hasModified = true
		}

		fmt.Fprintf(w, "  Feature %s:\n", yellow(ch.ID))
		for _, ac := range ch.AttributeChanges {
			oldStr := formatValue(ac.OldValue)
			newStr := formatValue(ac.NewValue)
			fmt.Fprintf(w, "    %s: %s → %s\n", ac.Field, red(oldStr), green(newStr))
		}
		fmt.Fprintln(w)
	}

	return nil
}

// formatStatus returns a colored status indicator.
func formatStatus(ct diff.ChangeType, green, red, yellow func(a ...interface{}) string) string {
	switch ct {
	case diff.Added:
		return green("+ added")
	case diff.Removed:
		return red("- removed")
	case diff.Modified:
		return yellow("~ modified")
	default:
		return "= unchanged"
	}
}

// formatAttributeChanges summarizes attribute changes for the table.
func formatAttributeChanges(changes []diff.AttributeChange, red, green func(a ...interface{}) string) string {
	if len(changes) == 0 {
		return ""
	}

	fields := make([]string, 0, len(changes))
	for _, ac := range changes {
		fields = append(fields, ac.Field)
	}

	if len(fields) <= 3 {
		return strings.Join(fields, ", ")
	}
	return fmt.Sprintf("%s +%d more", strings.Join(fields[:3], ", "), len(fields)-3)
}

// formatValue converts a property value to a display string.
func formatValue(v interface{}) string {
	if v == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%v", v)
}

// init disables color when stdout is not a terminal.
func init() {
	if fileInfo, _ := os.Stdout.Stat(); fileInfo != nil {
		if (fileInfo.Mode() & os.ModeCharDevice) == 0 {
			color.NoColor = true
		}
	}
}
