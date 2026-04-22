package main

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fr-son/tt/cmd"
	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

func main() {
	outDir := "docs/content/docs/reference/commands"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatal(err)
	}
	if err := genMarkdownTree(cmd.RootCmd(), outDir); err != nil {
		log.Fatal(err)
	}
}

func genMarkdownTree(root *cobra.Command, dir string) error {
	identLink := func(s string) string { return s }
	for _, c := range allCommands(root) {
		var buf bytes.Buffer
		if err := doc.GenMarkdownCustom(c, &buf, identLink); err != nil {
			return err
		}
		content := stripCobraFooter(buf.Bytes())
		name := strings.ReplaceAll(c.CommandPath(), " ", "_") + ".md"
		if err := os.WriteFile(filepath.Join(dir, name), content, 0644); err != nil {
			return err
		}
	}
	return nil
}

func allCommands(c *cobra.Command) []*cobra.Command {
	cmds := []*cobra.Command{c}
	for _, sub := range c.Commands() {
		cmds = append(cmds, allCommands(sub)...)
	}
	return cmds
}

func stripCobraFooter(b []byte) []byte {
	if idx := bytes.LastIndex(b, []byte("\n###### Auto generated")); idx != -1 {
		return append(b[:idx], '\n')
	}
	return b
}
