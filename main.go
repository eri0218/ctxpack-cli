// Command ctxpack packs retrieved snippets into a token-bounded context block.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/eri0218/ctxpack-cli/loader"
	"github.com/eri0218/ctxpack-cli/pack"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ctxpack:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	budget := fs.Int("budget", 2048, "token budget for the packed block")
	charsPerToken := fs.Int("chars-per-token", 4, "characters per token estimate")
	format := fs.String("format", "text", "output format: text or json")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: ctxpack [flags] <dir|file.json|https://...>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected one snippet target, got %d", fs.NArg())
	}
	snippets, err := loader.Load(fs.Arg(0))
	if err != nil {
		return err
	}
	block, err := pack.Pack(snippets, pack.Options{Budget: *budget, CharsPerToken: *charsPerToken})
	if err != nil {
		return err
	}
	if *format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(block)
	}
	if *format != "text" {
		return fmt.Errorf("unknown format %q", *format)
	}
	fmt.Fprint(out, block.Text)
	if block.Text != "" {
		fmt.Fprintln(out)
	}
	fmt.Fprintf(os.Stderr, "kept %d of %d snippets, ~%d tokens\n", len(block.Used), len(block.Used)+len(block.Skipped), block.Tokens)
	return nil
}
