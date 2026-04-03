## taskman completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(taskman completion zsh)

To load completions for every new session, execute once:

#### Linux:

	taskman completion zsh > "${fpath[1]}/_taskman"

#### macOS:

	taskman completion zsh > $(brew --prefix)/share/zsh/site-functions/_taskman

You will need to start a new shell for this setup to take effect.


```
taskman completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
  -f, --file string   task file (default is taskman.json in current directory)
```

### SEE ALSO

* [taskman completion](taskman_completion.md)	 - Generate the autocompletion script for the specified shell

