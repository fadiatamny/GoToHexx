package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func ProcessFile(inputFile string, outputFile string) error {
	openInputFile, openInputFileError := os.Open(inputFile)

	if openInputFileError != nil {
		return fmt.Errorf("failed to open input file %s: %w", inputFile, openInputFileError)
	}

	defer openInputFile.Close()

	outputFileAbs := filepath.Clean(outputFile)

	outFile, writeErr := os.Create(outputFileAbs)
	if writeErr != nil {
		return fmt.Errorf("failed to create output file: %w", writeErr)
	}

	defer outFile.Close()

	chunkSize := 16
	buffer := make([]byte, chunkSize)
	offset := 0

	for {
		readBytes, err := openInputFile.Read(buffer)

		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return fmt.Errorf("failed to read input file %s: %w", inputFile, err)
		}

		if readBytes == 0 {
			break
		}

		fmt.Fprintf(outFile, "%08X\t", offset)
		for i := 0; i < readBytes; i++ {
			fmt.Fprintf(outFile, "%02X ", buffer[i])
		}
		fmt.Fprintln(outFile)
		offset += readBytes
	}

	return nil
}
