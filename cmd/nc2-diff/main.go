// Command nc2-diff compares the documented permissions of two roles.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	clw "github.com/cloudlabworks/clw-go"
)

func run() error {
	cloud := flag.String("cloud", "gcp", "cloud to compare")
	left := flag.String("left", "console-sa", "left role")
	right := flag.String("right", "nodes-sa", "right role")
	output := flag.Bool("json", false, "include names and source metadata as JSON")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c := clw.Client{}
	a, err := c.Lookup(ctx, *cloud, *left)
	if err != nil {
		return err
	}
	b, err := c.Lookup(ctx, *cloud, *right)
	if err != nil {
		return err
	}
	diffs := clw.Compare(a, b)
	if *output {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(struct {
			Left        clw.Role         `json:"left"`
			Right       clw.Role         `json:"right"`
			Differences []clw.Difference `json:"differences"`
		}{a, b, diffs})
	}
	fmt.Printf("Documented lists for %s\n%-24s %16s %10s %16s\n", a.Cloud, "List", a.Role+" only", "Shared", b.Role+" only")
	for _, d := range diffs {
		fmt.Printf("%-24s %16d %10d %16d\n", d.List, len(d.OnlyLeft), len(d.Both), len(d.OnlyRight))
	}
	fmt.Printf("Sources\n%s (%s) %s\n%s (%s) %s\n", a.Role, a.Source.LastUpdated, a.Source.URL, b.Role, b.Source.LastUpdated, b.Source.URL)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
