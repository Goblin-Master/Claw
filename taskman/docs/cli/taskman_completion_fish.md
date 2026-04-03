## taskman completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	taskman completion fish | source

To load completions for every new session, execute once:

	taskman completion fish > ~/.config/fish/completions/taskman.fish

You will need to start a new shell for this setup to take effect.


```
taskman completion fish [flags]
```

### Options

```
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
  -f, --file string   task file (default is taskman.json in current directory)
```

### SEE ALSO

* [taskman completion](taskman_completion.md)	 - Generate the autocompletion script for the specified shell

