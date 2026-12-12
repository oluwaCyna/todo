# Go Task Manager

A simple command-line task management application built with Go.

This project was created as part of my journey learning Go, exploring its standard library, practicing file handling, JSON serialization, error handling, and building practical CLI applications.

## Features

- Create new tasks.
- List all saved tasks in a formatted terminal table.
- Update existing task properties.
- Delete tasks.
- Mark tasks as completed.
- Mark completed tasks as uncompleted.
- Assign priorities to tasks (1–5).
- Set task descriptions and due dates.
- Persist tasks locally using JSON.

## Technologies

- **Go** – Application logic.
- **JSON** – Local data persistence.
- **text/tabwriter** – Formatting terminal output.
- **bufio** – Reading terminal input.
- **fatih/color** – Colored terminal output.
- **Go standard library** – File handling, string manipulation, command-line arguments, and error handling.

## Requirements

- Go 1.18 or later.
- Git (optional, for cloning the repository).

## Installation

Clone the repository:

```bash
git clone <repository-url>
```

Navigate into the project directory:

```bash
cd <project-directory>
```

Install dependencies:

```bash
go mod tidy
```

Run the application:

```bash
go run .
```

## Usage

The application accepts commands through the terminal.

### 1. Create a task

```bash
go run . create
```

You'll be prompted to enter task details in the following format:

```text
title, description, priority, due date
```

Example:

```text
Learn Go, Build a CLI task manager, 5, 2026-12-20
```

**Input rules:**

- Title is required.
- Due date is required.
- Priority accepts values between 1 and 5.
- Priority defaults to 1 when left empty.
- Description is optional.

Example with optional fields omitted:

```text
Learn Go, , , 2026-12-20
```

### 2. List all tasks

```bash
go run . list
```

Displays all saved tasks in a formatted terminal table.

### 3. Mark a task as completed

```bash
go run . complete 1
```

Replace `1` with the ID of the task you want to complete.

### 4. Mark a task as uncompleted

```bash
go run . uncomplete 1
```

Marks the specified task as uncompleted again.

### 5. Update a task

```bash
go run . update title 1
```

The application prompts you to enter the new value.

Supported properties:

| Property    | Description             |
| ----------- | ----------------------- |
| title       | Update task title       |
| description | Update task description |
| priority    | Update task priority    |
| duedate     | Update task due date    |

Examples:

```bash
go run . update title 1
go run . update description 1
go run . update priority 1
go run . update duedate 1
```

### 6. Delete a task

```bash
go run . delete 1
```

Deletes the task with the specified ID.

## Data Persistence

Tasks are stored locally in a JSON file named `tasks.json`.

The application automatically creates the storage directory if it doesn't exist.

The file is stored in the user's configuration directory:

- **Windows:** `%AppData%\gotask\tasks.json`
- **Linux:** `~/.config/gotask/tasks.json`
- **macOS:** `~/Library/Application Support/gotask/tasks.json`

Your tasks remain saved between application runs, and you don't need to run the application from a specific directory.

The application uses Go's `encoding/json` package to serialize and deserialize task data.

Example task structure:

```json
[
  {
    "ID": 1,
    "Title": "Learn Go",
    "Description": "Build a CLI task manager",
    "Priority": 5,
    "DueDate": "2026-12-20",
    "Completed": false
  }
]
```

The JSON file is created automatically when the application saves its first task.

## Project Structure

```text
.
├── main.go
├── go.mod
├── go.sum
└── tasks.json
```

- `main.go` – Application entry point, command handling, task operations, and file persistence.
- `go.mod` – Go module and dependency definitions.
- `go.sum` – Dependency checksums.
- `tasks.json` – Local task storage (generated automatically).

## Learning Objectives

This project helped me practice:

- Go structs and methods.
- Slices and maps.
- Functions and error handling.
- Working with command-line arguments using `os.Args`.
- Reading terminal input using `bufio.Scanner`.
- Reading and writing files using the `os` package.
- JSON marshaling and unmarshaling.
- String manipulation.
- Formatting terminal output using `text/tabwriter`.
- Working with third-party Go packages.

## Future Improvements

Potential features for future versions:

- Search tasks by title.
- Filter tasks by priority.
- Filter completed and uncompleted tasks.
- Sort tasks by due date.
- Detect overdue tasks.
- Improve input parsing with CSV support.
- Add unit tests.
- Introduce a better CLI interface with command flags.

## License

This project is open-source and available for learning and educational purposes.
