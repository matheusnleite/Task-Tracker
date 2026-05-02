package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

const fileName = "data.json"

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Printf("Usage: task-cli <command> [arguments]")
		return
	} else {
		command := args[1]
		switch command {
		case "add":
			if len(args) < 3 {
				fmt.Printf("Usage: task-cli add <task-name>\n")
				return
			}
			taskDescription := args[2]
			addTask(taskDescription)
		case "update":
			fmt.Printf("updating a task...")
			return
		case "delete":
			fmt.Printf("deleting a task...")
			return
		default:
			fmt.Printf("Unknown command")
			return
		}
	}
}

func ensureJSONFile() {
	_, err := os.Stat(fileName)

	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Println("Error checking file:", err)
			return
		}
		fmt.Println("Json file not exist. Creating...")

		emptyJSON := []byte("[]")

		err = os.WriteFile(fileName, emptyJSON, 0644)
		if err != nil {
			fmt.Println("Error creating file", err)
		}
		fmt.Println("JSON file created:", fileName)
	}

}

func generateID(tasks []Task) int {
	max := 0

	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func addTask(taskDescription string) {
	ensureJSONFile()
	var tasks []Task

	fileData, err := os.ReadFile(fileName)
	if err == nil {
		json.Unmarshal(fileData, &tasks)
	}

	newID := generateID(tasks)

	newTask := Task{
		ID:          newID,
		Description: taskDescription,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tasks = append(tasks, newTask)

	jsonData, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
		return
	}

	err = os.WriteFile(fileName, jsonData, 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
	}

	fmt.Println("Task created with ID:", newID)

}
