# todo

A simple command-line todo list manager that organizes tasks by category.

## Overview

`todo` is a lightweight tool for managing your tasks directly from the terminal. It stores your todos in plain text files organized by category, making them easy to read, edit, and version control.

All todos are stored in `~/.todo/` as separate `.todo` files for each category.

## Installation

```bash
go build -o todo
# Move to somewhere in your PATH, e.g.:
sudo mv todo /usr/local/bin/
```

## Usage

### Add a task to a category
```bash
todo life buy groceries and walk the dog
```
This appends `[ ] buy groceries and walk the dog` to `~/.todo/life.todo`

### List tasks in a category
```bash
todo life
```
Displays all tasks in the "life" category.

### List all categories
```bash
todo list
```
Shows all available todo categories.

### Other commands
```bash
todo help       # Display help text
todo version    # Show version information
```

## Examples

```bash
# Add work tasks
todo work finish quarterly report
todo work schedule team meeting

# Add personal tasks
todo life call mom
todo life fix leaky faucet

# View work todos
todo work

# See all your categories
todo list
```

## File Format

Todos are stored as plain text files with checkboxes:
```
[ ] buy groceries and walk the dog
[ ] finish quarterly report
[ ] call mom
```

You can manually edit these files in `~/.todo/` with any text editor.

## Author

Written by Antonio Allis

## License

Version 0.1.0

