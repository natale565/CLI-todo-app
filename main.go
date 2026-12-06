package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// task struct
type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func SaveTasks(tasks []Task) error {
	jsonData, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	return os.WriteFile("savedTasks.json", jsonData, 0644)
}

func LoadTasks() ([]Task, error) {
	jsonData, err := os.ReadFile("savedTasks.json")
		if err != nil {
			return nil, err
		}
	loadedTasks := []Task{}
	
	if err := json.Unmarshal(jsonData, &loadedTasks); err != nil {
		return nil, err
	}
	return loadedTasks, nil
}

// function DisplayMenu
func DisplayMenu() {
	fmt.Println("Task Manager")
	fmt.Println()

	fmt.Println("1. Add Task")
	fmt.Println("2. View Tasks")
	fmt.Println("3. Complete Task")
	fmt.Println("4. Delete Task")
	fmt.Println("5. Exit")
	fmt.Println()
}

// function AddTask(tasks []Task)
func AddTask(tasks []Task) []Task {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter Your Task Title: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("An error occurred:", err)
		return tasks
	}

	input = strings.TrimSpace(input)

	if input == "" {
		fmt.Println("Task Title cannot be empty.")
		return tasks
	}

	maxID := 0

	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}

	nextId := maxID + 1

	newTask := Task{
		ID:        nextId,
		Title:     input,
		Completed: false,
	}

	tasks = append(tasks, newTask)
	fmt.Println()

	return tasks

}

// function ViewTasks(tasks []Task)
func ViewTasks(tasks []Task) {

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	for _, task := range tasks {
		if task.Completed {
			fmt.Printf("%d. [X] %s\n", task.ID, task.Title)
		} else {
			fmt.Printf("%d. [ ] %s\n", task.ID, task.Title)
		}
	}
}

// function CompleteTask(tasks []Task)
func CompleteTask(tasks []Task) {

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	ViewTasks(tasks)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Please enter a task ID")

	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error occurred.")
		return
	}

	input = strings.TrimSpace(input)

	taskChoice, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("No task ID found")
		return
	}

	found := false

	for i, task := range tasks {
		if task.ID == taskChoice {
			tasks[i].Completed = true
			found = true
			break

		}
	}
	if !found {
		fmt.Println("Task not found")
	}
}

// function DeleteTask(task []Task)
func DeleteTask(tasks []Task) []Task {

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return tasks
	}

	ViewTasks(tasks)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Choose a task ID to delete.")

	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("An Error occurred.")
		return tasks
	}

	input = strings.TrimSpace(input)

	taskChoice, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("No task ID found")
		return tasks
	}

	found := false

	for i, task := range tasks {
		if task.ID == taskChoice {
			tasks = slices.Delete(tasks, i, i+1)
			found = true
			break

		}

	}
	if !found {
		fmt.Println("Task not found")
	}

	return tasks

}

func main() {

	tasks := []Task{}
	menuChoice := 0
	reader := bufio.NewReader(os.Stdin)

	for menuChoice != 5 {

		DisplayMenu()

		fmt.Print("Enter your choice: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("An error occurred:", err)
			continue
		}

		input = strings.TrimSpace(input)

		menuChoice, err = strconv.Atoi(input)
		if err != nil {
			fmt.Println("Please enter a number from 1 to 5.")
			continue
		}

		switch menuChoice {
		case 1:
			tasks = AddTask(tasks)
		case 2:
			ViewTasks(tasks)
		case 3:
			CompleteTask(tasks)
		case 4:
			tasks = DeleteTask(tasks)
		case 5:
			fmt.Println("Goodbye!")
		default:
			fmt.Println("Invalid menu option. Pick a number from 1 to 5")
		}

	}

}
