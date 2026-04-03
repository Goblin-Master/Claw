package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

// DocgenCommand 创建文档生成命令
func DocgenCommand() *cobra.Command {
	var out string
	var format string
	var frontmatter bool

	cmd := &cobra.Command{
		Use:   "docgen",
		Short: "Generate LLM-friendly CLI documentation",
		Long:  "Generate Markdown, Man, or ReST documentation for the taskman CLI",
		Example: `  # Generate Markdown documentation
  taskman docgen

  # Generate Markdown with front matter for static sites
  taskman docgen --frontmatter

  # Generate Man pages
  taskman docgen --format man --out ./man`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := os.MkdirAll(out, 0o755); err != nil {
				return fmt.Errorf("failed to create output directory: %w", err)
			}

			root := cmd.Root()
			root.DisableAutoGenTag = true // 稳定、可重现的文件（无时间戳页脚）

			switch format {
			case "markdown":
				if frontmatter {
					prep := func(filename string) string {
						base := filepath.Base(filename)
						name := strings.TrimSuffix(base, filepath.Ext(base))
						title := strings.ReplaceAll(name, "_", " ")
						return fmt.Sprintf("---\ntitle: %q\nslug: %q\ndescription: \"CLI reference for %s\"\n---\n\n", title, name, title)
					}
					link := func(name string) string { return strings.ToLower(name) }
					if err := doc.GenMarkdownTreeCustom(root, out, prep, link); err != nil {
						return fmt.Errorf("failed to generate markdown documentation: %w", err)
					}
				} else {
					if err := doc.GenMarkdownTree(root, out); err != nil {
						return fmt.Errorf("failed to generate markdown documentation: %w", err)
					}
				}
			case "man":
				hdr := &doc.GenManHeader{Title: strings.ToUpper(root.Name()), Section: "1"}
				if err := doc.GenManTree(root, hdr, out); err != nil {
					return fmt.Errorf("failed to generate man pages: %w", err)
				}
			case "rest":
				if err := doc.GenReSTTree(root, out); err != nil {
					return fmt.Errorf("failed to generate ReST documentation: %w", err)
				}
			default:
				return fmt.Errorf("unknown format: %s", format)
			}

			fmt.Printf("Generated documentation in %s format to %s\n", format, out)
			return nil
		},
	}

	cmd.Flags().StringVarP(&out, "out", "o", "./docs/cli", "output directory")
	cmd.Flags().StringVarP(&format, "format", "t", "markdown", "documentation format (markdown|man|rest)")
	cmd.Flags().BoolVarP(&frontmatter, "frontmatter", "F", false, "prepend YAML front matter to markdown")
	return cmd
}
