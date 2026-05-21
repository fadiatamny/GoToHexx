package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	argsLength := len(os.Args)

	if argsLength < 2 {
		log.Fatal("Usage: ./main <input_file> [output_file]")
	}

	inputFile := os.Args[1]
	var outputFile string
	if argsLength >= 3 {
		outputFile = os.Args[2]
	} else {
		outputFile = "./dumps/outputFile.txt"
	}

	parentDir := filepath.Dir(outputFile)

	if err := os.MkdirAll(parentDir, 0755); err != nil {
		log.Fatal("failed to create destination directory %s: %w", parentDir, err)
	}

	err := ProcessFile(inputFile, outputFile)

	if err != nil {
		log.Fatalf("File processing failed: %v", err)
	}

	fmt.Println("File processing completed successfully!")
}
