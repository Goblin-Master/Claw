## taskman completion powershell

Generate the autocompletion script for powershell

### Synopsis

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	taskman completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.


```
taskman completion powershell [flags]
```

### Options

```
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
  -f, --file string   task file (default is taskman.json in current directory)
```

### SEE ALSO

* [taskman completion](taskman_completion.md)	 - Generate the autocompletion script for the specified shell

