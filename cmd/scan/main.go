package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

// main reads the sample from the repository root.
func main() {
	if err := scan(); err != nil {
		log.Fatal(err)
	}
}

// scan reads one token at a time and prints it.
func scan() error {
	file, err := os.Open("input.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// Set an optional split function here.
	for scanner.Scan() {
		token := scanner.Text()
		fmt.Printf("%q\n", token)
	}
	return scanner.Err()
}
