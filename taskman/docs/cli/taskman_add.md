## taskman add

Add a new task

### Synopsis

Add a new task with description and optional priority (high, medium, low)

```
taskman add [description] [flags]
```

### Examples

```
  # Add a task with medium priority
  taskman add "Buy groceries"

  # Add a task with high priority
  taskman add --priority high "Finish project deadline"
```

### Options

```
  -h, --help              help for add
  -p, --priority string   task priority (high, medium, low) (default "medium")
```

### Options inherited from parent commands

```
  -f, --file string   task file (default is taskman.json in current directory)
```

### SEE ALSO

* [taskman](taskman.md)	 - A personal task manager

