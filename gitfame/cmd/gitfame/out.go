//go:build !solution

package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"
)

func out(finalResults []*AuthorStats) {
	switch format {
	case "csv":
		w := csv.NewWriter(os.Stdout)
		defer w.Flush()

		err := w.Write([]string{"Name", "Lines", "Commits", "Files"})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Err: %v\n", err.Error())
			os.Exit(1)
		}

		for _, s := range finalResults {
			err = w.Write([]string{
				s.name,
				strconv.Itoa(s.lines),
				strconv.Itoa(s.commits),
				strconv.Itoa(s.files),
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "Err: %v\n", err.Error())
				os.Exit(1)
			}
		}

	case "json":
		enc := json.NewEncoder(os.Stdout)
		//enc.SetIndent("", "  ")
		var output []map[string]interface{}
		for _, s := range finalResults {
			output = append(output, map[string]interface{}{
				"name":    s.name,
				"lines":   s.lines,
				"commits": s.commits,
				"files":   s.files,
			})
		}
		if err := enc.Encode(output); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}

	case "json-lines":
		for _, s := range finalResults {
			entry := map[string]interface{}{
				"name":    s.name,
				"lines":   s.lines,
				"commits": s.commits,
				"files":   s.files,
			}
			line, err := json.Marshal(entry)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error encoding JSON-lines: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(string(line))
		}

	case "tabular", "":
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
		fmt.Fprintln(tw, "Name\tLines\tCommits\tFiles")
		for _, s := range finalResults {
			fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", s.name, s.lines, s.commits, s.files)
		}
		tw.Flush()

	default:
		err := fmt.Errorf("unknown format '%s'", format)
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
