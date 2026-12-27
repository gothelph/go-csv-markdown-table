// Render a small UTF-8 CSV file as a Markdown table.
package main

import (
	"bytes"
	"encoding/csv"
	"flag"
	"fmt"
	"html"
	"os"
	"strings"
	"unicode/utf8"
)

func cell(text string) string {
	text = html.EscapeString(strings.TrimSpace(text))
	return strings.NewReplacer(
		"\\", "&#92;", "|", "&#124;", "`", "&#96;",
		"\r\n", "<br>", "\r", "<br>", "\n", "<br>",
		"*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "~", "\\~",
	).Replace(text)
}

func run() error {
	delimiter := flag.String("delimiter", ",", "one-character CSV delimiter, for example ;")
	flag.Parse()
	separator := []rune(*delimiter)
	if flag.NArg() != 1 || len(separator) != 1 || !utf8.ValidString(*delimiter) {
		return fmt.Errorf("usage: csv-markdown [-delimiter CHAR] FILE")
	}
	data, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		return err
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(data) {
		return fmt.Errorf("CSV must be valid UTF-8")
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = separator[0]
	rows, err := reader.ReadAll()
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("CSV is empty; a header row is required")
	}
	for index, row := range rows {
		cells := make([]string, len(row))
		for column, text := range row {
			cells[column] = cell(text)
		}
		fmt.Println("| " + strings.Join(cells, " | ") + " |")
		if index == 0 {
			for column := range cells {
				cells[column] = "---"
			}
			fmt.Println("| " + strings.Join(cells, " | ") + " |")
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
