package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

var todoPath string = ".todo/"

func printHelpText() {
	fmt.Println("Usage: todo [category] [task] - Add a task")
	fmt.Println("       todo [category]        - List all tasks in a category")
	fmt.Println("       todo list              - List all categories")
	fmt.Println("       todo help              - Print this help text")
	fmt.Println("       todo version           - Print version information")
}

func printVersionText() {
	fmt.Println("todo version 0.1.0 written by Antonio Allis")
	fmt.Println("Current todos are stored at ~/" + todoPath)
}

func listAllCategories() error {
	fmt.Println("Listing all categories:")
	entries, err := os.ReadDir(todoPath)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".todo") {
			fmt.Printf("\t%s\n", e.Name())
		}
	}
	return nil
}

func listTodos(category string) error {
	fmt.Printf("Listing todos for %s:\n", category)
	myPath := filepath.Join(todoPath, category+".todo")
	data, err := os.ReadFile(myPath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if line != "" {
			fmt.Printf("\t%s\n", line)
		}
	}

	return nil
}

func addTodo(category string, todoText string) error {
	fmt.Printf("Adding to %s: %s\n", category, todoText)
	myPath := filepath.Join(todoPath, category+".todo")

	f, err := os.OpenFile(myPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	if _, err := f.Write([]byte("[ ]" + todoText + "\n")); err != nil {
		return err
	}

	return nil
}

func main() {
	homePath, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	todoPath = filepath.Join(homePath, todoPath)

	if len(os.Args) <= 1 {
		printHelpText()
		os.Exit(1)
	}

	if os.Args[1] == "help" {
		printHelpText()
		os.Exit(0)
	}

	if os.Args[1] == "version" {
		printVersionText()
		os.Exit(0)
	}

	if os.Args[1] == "list" {
		err := listAllCategories()
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}

	category := os.Args[1]
	if len(os.Args) == 2 {
		err := listTodos(category)
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}

	task := strings.Join(os.Args[2:], " ")
	addTodo(category, task)
	if err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}
