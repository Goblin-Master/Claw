## taskman completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(taskman completion bash)

To load completions for every new session, execute once:

#### Linux:

	taskman completion bash > /etc/bash_completion.d/taskman

#### macOS:

	taskman completion bash > $(brew --prefix)/etc/bash_completion.d/taskman

You will need to start a new shell for this setup to take effect.


```
taskman completion bash
```

### Options

```
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
  -f, --file string   task file (default is taskman.json in current directory)
```

### SEE ALSO

* [taskman completion](taskman_completion.md)	 - Generate the autocompletion script for the specified shell

