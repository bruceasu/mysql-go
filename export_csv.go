package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

func runExportCSV(rows *sql.Rows, cols []string, values []sql.NullString, ptrs []any, outputFile string, tuplesOnly bool) error {
	var out io.Writer = os.Stdout
	if outputFile != "" {
		f, err := os.Create(outputFile)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer f.Close()
		out = f
	}

	w := csv.NewWriter(out)
	if !tuplesOnly && len(cols) > 0 {
		if err := w.Write(cols); err != nil {
			return fmt.Errorf("csv write header: %w", err)
		}
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scan error: %w", err)
		}
		parts := make([]string, len(cols))
		for j, v := range values {
			if v.Valid {
				parts[j] = v.String
			} else {
				parts[j] = ""
			}
		}
		if err := w.Write(parts); err != nil {
			return fmt.Errorf("csv write row: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return fmt.Errorf("csv flush error: %w", err)
	}
	return nil
}

func runTextOutput(rows *sql.Rows, cols []string, values []sql.NullString, ptrs []any, outputFile string, tuplesOnly bool) error {
	var out io.Writer = os.Stdout
	if outputFile != "" {
		f, err := os.Create(outputFile)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer f.Close()
		out = f
	}

	if !tuplesOnly && len(cols) > 0 {
		fmt.Fprintln(out, strings.Join(cols, "|"))
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("scan error: %w", err)
		}
		parts := make([]string, len(cols))
		for j, v := range values {
			if v.Valid {
				parts[j] = v.String
			} else {
				parts[j] = ""
			}
		}
		if tuplesOnly {
			formatted := make([]string, len(parts))
			for j, p := range parts {
				formatted[j] = " " + p
			}
			fmt.Fprintln(out, strings.Join(formatted, "|"))
		} else {
			fmt.Fprintln(out, strings.Join(parts, "|"))
		}
	}
	return nil
}
