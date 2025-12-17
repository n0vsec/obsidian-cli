package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"

	"github.com/olekukonko/tablewriter"
)

// Format represents an output format
type Format string

const (
	FormatJSON     Format = "json"
	FormatJSONL    Format = "jsonl"
	FormatText     Format = "text"
	FormatMarkdown Format = "markdown"
)

// Formatter handles output formatting
type Formatter struct {
	format Format
	out    io.Writer
	err    io.Writer
}

// NewFormatter creates a formatter with the specified format
func NewFormatter(format string) *Formatter {
	return &Formatter{
		format: Format(format),
		out:    os.Stdout,
		err:    os.Stderr,
	}
}

// WithWriter sets a custom output writer
func (f *Formatter) WithWriter(w io.Writer) *Formatter {
	f.out = w
	return f
}

// WithErrorWriter sets a custom error writer
func (f *Formatter) WithErrorWriter(w io.Writer) *Formatter {
	f.err = w
	return f
}

// Format returns the current format
func (f *Formatter) Format() Format {
	return f.format
}

// Output writes data in the configured format
func (f *Formatter) Output(data interface{}) error {
	switch f.format {
	case FormatJSON:
		return f.outputJSON(data)
	case FormatJSONL:
		return f.outputJSONL(data)
	case FormatText:
		return f.outputText(data)
	case FormatMarkdown:
		return f.outputMarkdown(data)
	default:
		return f.outputText(data)
	}
}

func (f *Formatter) outputJSON(data interface{}) error {
	enc := json.NewEncoder(f.out)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func (f *Formatter) outputJSONL(data interface{}) error {
	// Handle slices for JSONL (one JSON object per line)
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Slice {
		enc := json.NewEncoder(f.out)
		for i := 0; i < v.Len(); i++ {
			if err := enc.Encode(v.Index(i).Interface()); err != nil {
				return err
			}
		}
		return nil
	}
	return json.NewEncoder(f.out).Encode(data)
}

func (f *Formatter) outputText(data interface{}) error {
	// For strings, output directly
	if s, ok := data.(string); ok {
		fmt.Fprintln(f.out, s)
		return nil
	}

	// For slices of strings, output one per line
	if ss, ok := data.([]string); ok {
		for _, s := range ss {
			fmt.Fprintln(f.out, s)
		}
		return nil
	}

	// For other types, fall back to JSON
	return f.outputJSON(data)
}

func (f *Formatter) outputMarkdown(data interface{}) error {
	// For strings, output directly
	if s, ok := data.(string); ok {
		fmt.Fprintln(f.out, s)
		return nil
	}

	// For other types, fall back to JSON in a code block
	fmt.Fprintln(f.out, "```json")
	if err := f.outputJSON(data); err != nil {
		return err
	}
	fmt.Fprintln(f.out, "```")
	return nil
}

// OutputTable writes tabular data
func (f *Formatter) OutputTable(headers []string, rows [][]string) {
	switch f.format {
	case FormatJSON:
		f.tableToJSON(headers, rows)
	case FormatJSONL:
		f.tableToJSONL(headers, rows)
	case FormatMarkdown:
		f.tableToMarkdown(headers, rows)
	default:
		f.tableToText(headers, rows)
	}
}

func (f *Formatter) tableToText(headers []string, rows [][]string) {
	table := tablewriter.NewWriter(f.out)
	table.SetHeader(headers)
	table.SetBorder(false)
	table.SetAutoWrapText(false)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetTablePadding("  ")
	table.SetNoWhiteSpace(true)
	table.AppendBulk(rows)
	table.Render()
}

func (f *Formatter) tableToJSON(headers []string, rows [][]string) {
	result := make([]map[string]string, len(rows))
	for i, row := range rows {
		item := make(map[string]string)
		for j, header := range headers {
			if j < len(row) {
				item[header] = row[j]
			}
		}
		result[i] = item
	}
	f.outputJSON(result)
}

func (f *Formatter) tableToJSONL(headers []string, rows [][]string) {
	enc := json.NewEncoder(f.out)
	for _, row := range rows {
		item := make(map[string]string)
		for j, header := range headers {
			if j < len(row) {
				item[header] = row[j]
			}
		}
		enc.Encode(item)
	}
}

func (f *Formatter) tableToMarkdown(headers []string, rows [][]string) {
	// Header row
	fmt.Fprint(f.out, "|")
	for _, h := range headers {
		fmt.Fprintf(f.out, " %s |", h)
	}
	fmt.Fprintln(f.out)

	// Separator
	fmt.Fprint(f.out, "|")
	for range headers {
		fmt.Fprint(f.out, " --- |")
	}
	fmt.Fprintln(f.out)

	// Data rows
	for _, row := range rows {
		fmt.Fprint(f.out, "|")
		for _, cell := range row {
			fmt.Fprintf(f.out, " %s |", cell)
		}
		fmt.Fprintln(f.out)
	}
}

// Error writes an error message to stderr
func (f *Formatter) Error(err error) {
	if f.format == FormatJSON || f.format == FormatJSONL {
		json.NewEncoder(f.err).Encode(map[string]string{
			"error": err.Error(),
		})
	} else {
		fmt.Fprintln(f.err, "Error:", err)
	}
}

// ErrorWithCode writes an error with an exit code hint
func (f *Formatter) ErrorWithCode(err error, code int) {
	if f.format == FormatJSON || f.format == FormatJSONL {
		json.NewEncoder(f.err).Encode(map[string]interface{}{
			"error": err.Error(),
			"code":  code,
		})
	} else {
		fmt.Fprintln(f.err, "Error:", err)
	}
}

// Print writes a message to stdout
func (f *Formatter) Print(msg string) {
	fmt.Fprintln(f.out, msg)
}

// Printf writes a formatted message to stdout
func (f *Formatter) Printf(format string, args ...interface{}) {
	fmt.Fprintf(f.out, format, args...)
}
