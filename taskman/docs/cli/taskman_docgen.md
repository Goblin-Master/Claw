## taskman docgen

Generate LLM-friendly CLI documentation

### Synopsis

Generate Markdown, Man, or ReST documentation for the taskman CLI

```
taskman docgen [flags]
```

### Examples

```
  # Generate Markdown documentation
  taskman docgen

  # Generate Markdown with front matter for static sites
  taskman docgen --frontmatter

  # Generate Man pages
  taskman docgen --format man --out ./man
```

### Options

```
  -t, --format string   documentation format (markdown|man|rest) (default "markdown")
  -F, --frontmatter     prepend YAML front matter to markdown
  -h, --help            help for docgen
  -o, --out string      output directory (default "./docs/cli")
```

### Options inherited from parent commands

```
  -f, --file string   task file (default is taskman.json in current directory)
```

### SEE ALSO

* [taskman](taskman.md)	 - A personal task manager

