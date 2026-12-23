package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"golang.org/x/term"
)

func (a *app) list(query string, args ...any) error {
	rows, err := a.db.Query(a.ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	var headings []string
	for _, column := range rows.FieldDescriptions() {
		headings = append(headings, columnHeading(column.Name))
	}
	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) ([]string, error) {
		values, err := row.Values()
		if err != nil {
			return nil, err
		}
		cells := make([]string, len(values))
		for i, value := range values {
			cells[i] = displayValue(value)
		}
		return cells, nil
	})
	if err != nil {
		return err
	}
	return writeList(os.Stdout, terminalWidth(), headings, records)
}

func terminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return 80
	}
	return width
}

func columnHeading(name string) string {
	switch name {
	case "id":
		return "ID"
	case "stock_q":
		return "Stock"
	case "is_active":
		return "Active"
	}
	heading := strings.ReplaceAll(name, "_", " ")
	if prefix, ok := strings.CutSuffix(heading, " id"); ok {
		heading = prefix + " ID"
	}
	first, size := utf8.DecodeRuneInString(heading)
	return string(unicode.ToUpper(first)) + heading[size:]
}

func displayValue(value any) string {
	switch value := value.(type) {
	case nil:
		return "-"
	case bool:
		if value {
			return "Yes"
		}
		return "No"
	case time.Time:
		return value.Local().Format("2006-01-02 15:04:05")
	default:
		quoted := strconv.QuoteToGraphic(fmt.Sprint(value))
		return quoted[1 : len(quoted)-1]
	}
}

func writeList(out io.Writer, width int, headings []string, records [][]string) error {
	if len(records) == 0 {
		_, err := fmt.Fprintln(out, "No results.")
		return err
	}

	columnWidths := make([]int, len(headings))
	for i, heading := range headings {
		columnWidths[i] = utf8.RuneCountInString(heading)
	}
	for _, record := range records {
		for i, value := range record {
			columnWidths[i] = max(columnWidths[i], utf8.RuneCountInString(value))
		}
	}
	const columnGap = 2
	tableWidth := columnGap * (len(headings) - 1)
	for _, columnWidth := range columnWidths {
		tableWidth += columnWidth
	}
	if tableWidth > width {
		var output strings.Builder
		for i, record := range records {
			if i > 0 {
				output.WriteByte('\n')
			}
			writeFields(&output, width, headings, record)
		}
		_, err := io.WriteString(out, output.String())
		return err
	}

	table := tabwriter.NewWriter(out, 0, 4, columnGap, ' ', 0)
	fmt.Fprintln(table, strings.Join(headings, "\t"))
	divider := make([]string, len(headings))
	for i, columnWidth := range columnWidths {
		divider[i] = strings.Repeat("-", columnWidth)
	}
	fmt.Fprintln(table, strings.Join(divider, "\t"))
	for _, record := range records {
		fmt.Fprintln(table, strings.Join(record, "\t"))
	}
	return table.Flush()
}

func writeFields(out *strings.Builder, width int, labels, values []string) {
	labelWidth := 0
	for _, label := range labels {
		labelWidth = max(labelWidth, utf8.RuneCountInString(label))
	}
	for i, label := range labels {
		prefix := fmt.Sprintf("  %-*s  ", labelWidth, label)
		if width-labelWidth < 20 {
			writeWrapped(out, "  ", label, width)
			prefix = "    "
		}
		writeWrapped(out, prefix, values[i], width)
	}
}

func writeWrapped(out *strings.Builder, prefix, value string, width int) {
	indent := utf8.RuneCountInString(prefix)
	available := max(1, width-indent)
	continuation := strings.Repeat(" ", indent)
	remaining := []rune(value)
	for len(remaining) > available {
		end := available
		for i := available; i > 0; i-- {
			if unicode.IsSpace(remaining[i]) {
				end = i
				break
			}
		}
		fmt.Fprintln(out, prefix+string(remaining[:end]))
		remaining = remaining[end:]
		for len(remaining) > 0 && unicode.IsSpace(remaining[0]) {
			remaining = remaining[1:]
		}
		prefix = continuation
	}
	if len(remaining) > 0 || prefix != continuation {
		fmt.Fprintln(out, prefix+string(remaining))
	}
}
