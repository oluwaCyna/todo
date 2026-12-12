package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"
)

func main() {
	taskData, err := getTaskFilePath()

	if err != nil {
		log.Fatal(err)
	}

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Please provide a command")
		return
	}

	switch args[1] {
	case "create":
		create(taskData)

	case "list":
		displayTasks(taskData)

	case "complete":
		if len(args) < 3 {
			fmt.Println("Please provide the task ID to mark as completed")
			return
		}
		taskID, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}
		updateTaskCompletion(taskData, taskID, true)
	case "uncomplete":
		if len(args) < 3 {
			fmt.Println("Please provide the task ID to mark as uncompleted")
			return
		}
		taskID, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}
		updateTaskCompletion(taskData, taskID, false)
	case "update":
		if len(args) < 3 {
			fmt.Println("Please provide the key to update")
			return
		}
		if len(args) < 4 {
			fmt.Println("Please provide the task ID to update")
			return
		}
		// because of ease of use in terminal, we use "duedate" instead of "dueDate"
		updateableKeys := []string{"title", "description", "priority", "duedate"}
		isValidKey := false
		for _, k := range updateableKeys {
			if args[2] == k {
				isValidKey = true
				break
			}
		}
		if !isValidKey {
			fmt.Println("Invalid key to update")
			return
		}
		taskID, err := strconv.Atoi(args[3])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}
		update(taskData, args[2], taskID)
	case "delete":
		if len(args) < 3 {
			fmt.Println("Please provide the task ID to delete")
			return
		}
		taskID, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}
		deleteTask(taskData, taskID)
	default:
		fmt.Println("Unknown command")
	}
}

func getTaskFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(configDir, "gotask")

	err = os.MkdirAll(appDir, 0755)
	if err != nil {
		return "", err
	}

	return filepath.Join(appDir, "tasks.json"), nil
}

func normalizeInput(input string) (map[string]string, error) {
	input = strings.TrimSpace(input)
	inputSlice := strings.Split(input, ",")

	if len(strings.Split(input, ",")) < 4 {
		return nil, errors.New("please provide input in required format: title, description, priority, due date")
	}

	if inputSlice[0] == "" {
		return nil, errors.New("title is required")
	}
	if inputSlice[3] == "" {
		return nil, errors.New("due date is required")
	}

	result := make(map[string]string)
	result["title"] = inputSlice[0]
	result["description"] = inputSlice[1]
	result["priority"] = inputSlice[2]
	if inputSlice[2] == "" {
		result["priority"] = "1"
	}
	result["dueDate"] = inputSlice[3]

	result["completed"] = "false"
	return result, nil
}

func create(taskData string) {
	scanner := bufio.NewScanner(os.Stdin)
	inputDesc := strings.Join([]string{"Enter task details(comma separated: title, description, priority(1-5), due date): ",
		"title & due date is required, priority is defaulted to 1 if empty: the rest can be empty but comma separated e.g title, , , due date"}, "\n")
	fmt.Println(color.BlueString(inputDesc))
	scanner.Scan()
	input := scanner.Text()

	if input == "" {
		fmt.Println(color.RedString("Title is required"))
		return
	}
	data, err := normalizeInput(input)
	if err != nil {
		fmt.Println(color.RedString(err.Error()))
		return
	}
	priority, err := validatePriority(data["priority"])
	if err != nil {
		fmt.Println(color.RedString(err.Error()))
		return
	}

	createAndSaveTask(taskData, data["title"], data["description"], priority, data["dueDate"])
}

func update(taskData string, key string, taskID int) {
	scanner := bufio.NewScanner(os.Stdin)
	inputDesc := strings.Join([]string{"Enter the new value for " + key}, "\n")
	fmt.Println(color.BlueString(inputDesc))
	scanner.Scan()
	input := scanner.Text()

	input = strings.TrimSpace(input)
	if input == "" {
		fmt.Println(color.RedString("Input is required"))
		return
	}

	if key == "priority" {
		priority, err := validatePriority(input)
		if err != nil {
			fmt.Println(color.RedString(err.Error()))
			return
		}

		input = strconv.Itoa(priority)
	}

	updateTask(taskData, taskID, key, input)
}

func validatePriority(input string) (int, error) {
	priority, err := strconv.Atoi(input)

	if err != nil {
		return 0, errors.New("priority must be a number")
	}

	if priority < 1 || priority > 5 {
		return 0, errors.New("priority must be between 1 and 5")
	}

	return priority, nil
}

type Task struct {
	ID          int
	Title       string
	Description string
	Priority    int
	DueDate     string
	Completed   bool
}

func generateID(tasks []Task) int {
	if len(tasks) == 0 {
		return 1
	}
	return tasks[len(tasks)-1].ID + 1
}

func createAndSaveTask(taskData string, title string, description string, priority int, dueDate string) {
	tasks, err := loadTasks(taskData)
	if err != nil {
		log.Fatal(err)
	}

	taskId := generateID(tasks)
	task := Task{
		ID:          taskId,
		Title:       title,
		Description: description,
		Priority:    priority,
		DueDate:     dueDate,
		Completed:   false,
	}

	tasks = append(tasks, task)
	if err := saveTasks(taskData, tasks); err != nil {
		log.Fatal(err)
	}

	log.Printf("Task created")
}

func displayTasks(taskData string) {
	tasks, err := loadTasks(taskData)
	if err != nil {
		log.Fatal(err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer w.Flush()
	fmt.Fprintln(w, "ID\tTitle\tDescription\tPriority\tDueDate\tCompleted")
	for _, task := range tasks {
		fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\t%t\n", task.ID, task.Title, task.Description, task.Priority, task.DueDate, task.Completed)
	}
}

func deleteTask(taskData string, taskID int) {
	tasks, err := loadTasks(taskData)
	if err != nil {
		log.Fatal(err)
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == taskID {
			tasks = append(tasks[:i], tasks[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	if err := saveTasks(taskData, tasks); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Task deleted")
}

func updateTaskCompletion(taskData string, taskID int, completed bool) {
	tasks, err := loadTasks(taskData)
	if err != nil {
		log.Fatal(err)
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == taskID {
			tasks[i].Completed = completed
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	if err := saveTasks(taskData, tasks); err != nil {
		log.Fatal(err)
	}

	if completed {
		fmt.Println("Task marked as completed")
	} else {
		fmt.Println("Task marked as uncompleted")
	}
}

func updateTask(taskData string, taskID int, key string, value string) {
	tasks, err := loadTasks(taskData)
	if err != nil {
		log.Fatal(err)
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == taskID {
			switch key {
			case "title":
				tasks[i].Title = value
			case "description":
				tasks[i].Description = value
			case "priority":
				priority, err := strconv.Atoi(value)
				if err != nil {
					log.Fatal(err)
				}
				tasks[i].Priority = priority
			case "duedate":
				tasks[i].DueDate = value
			default:
				fmt.Println("Invalid key")
				return
			}
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	if err := saveTasks(taskData, tasks); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Task updated")
}

func loadTasks(filename string) ([]Task, error) {
	data, err := os.ReadFile(filename)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Task{}, nil
		}

		return nil, err
	}

	if len(data) == 0 {
		return []Task{}, nil
	}

	var tasks []Task

	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

func saveTasks(filename string, tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "    ")

	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
