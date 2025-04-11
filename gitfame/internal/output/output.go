package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	"gitlab.com/slon/shad-go/gitfame/internal/filesparser"
)

// Outputs repository statistics in the specified format; returns an error in case of failure
func Output(finalResults []*filesparser.AuthorStats, format string) error {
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
				s.Name,
				strconv.Itoa(s.Lines),
				strconv.Itoa(s.Commits),
				strconv.Itoa(s.Files),
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "Err: %v\n", err.Error())
				os.Exit(1)
			}
		}

	case "json":
		enc := json.NewEncoder(os.Stdout)
		if err := enc.Encode(finalResults); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}

	case "json-lines":
		for _, s := range finalResults {
			line, err := json.Marshal(s)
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
			fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", s.Name, s.Lines, s.Commits, s.Files)
		}
		tw.Flush()

	default:
		err := fmt.Errorf("unknown format '%s'", format)
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	return nil
}
