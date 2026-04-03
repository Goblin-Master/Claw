## taskman list

List all tasks

### Synopsis

List tasks with optional filtering by completion status

```
taskman list [flags]
```

### Examples

```
  # List pending tasks only
  taskman list

  # List all tasks including completed ones
  taskman list --all
```

### Options

```
  -a, --all    show completed tasks too
  -h, --help   help for list
```

### Options inherited from parent commands

```
  -f, --file string   task file (default is taskman.json in current directory)
```

### SEE ALSO

* [taskman](taskman.md)	 - A personal task manager

