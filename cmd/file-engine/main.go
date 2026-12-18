package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lpyaia/file-engine/internal/domain"
	"github.com/lpyaia/file-engine/internal/services"
)

const (
	DIRECTORY        = "directory"
	RECURSIVE_SEARCH = "recursive_search"
	MAX_WORKERS      = "workers"
)

func main() {
	fe := services.FileEngine{}

	start := time.Now()
	directory, workers, recursiveSearch := loadArgs()
	files := loadCsvFiles(directory, recursiveSearch)

	reportsChannel := make(chan domain.SalesTransactionsReport, len(files))
	filesChannel := make(chan string, len(files))

	var wg sync.WaitGroup
	wg.Add(workers)

	for _, file := range files {
		filesChannel <- file
	}

	close(filesChannel)

	for range workers {
		go func() {
			defer wg.Done()
			fe.ProcessFile(reportsChannel, filesChannel)
		}()
	}

	go func() {
		wg.Wait()
		close(reportsChannel)
	}()

	aggregatedReport := fe.AggregateResults(reportsChannel)

	fmt.Printf("Time elapsed: %d ms\n", time.Since(start).Milliseconds())
	writeJsonFile(directory, aggregatedReport)
}

func loadArgs() (directory string, workers int, recursiveSearch bool) {
	args := os.Args[1:]

	if len(args) < 2 || len(args)%2 != 0 {
		log.Fatal("Invalid arguments!")
	}

	argMap := make(map[string]string)

	for i := 0; i <= len(args)-1; i = i + 2 {
		argMap[args[i]] = args[i+1]
	}

	if _, ok := argMap[DIRECTORY]; !ok {
		log.Fatal("Argument directory is required.")
	}

	directory, _ = argMap[DIRECTORY]
	workers = 1
	recursiveSearch = false

	if value, ok := argMap[MAX_WORKERS]; ok {
		var err error
		workers, err = strconv.Atoi(value)
		if err != nil || workers < 1 {
			log.Fatal("Invalid worker value")
		}
	}

	if value, ok := argMap[RECURSIVE_SEARCH]; ok {
		var err error
		recursiveSearch, err = strconv.ParseBool(value)
		if err != nil {
			log.Fatal("Invalid recursive search value")
		}
	}

	return
}

func loadCsvFiles(baseDirectory string, recursiveSearch bool) []string {
	files := make([]string, 0)
	queue := []string{baseDirectory}

	for len(queue) > 0 {
		currentDir := queue[0]
		nextDirectories, err := os.ReadDir(currentDir)
		if err != nil {
			log.Fatal("Invalid directory.", err)
		}

		queue = queue[1:]

		for _, dir := range nextDirectories {
			if dir.IsDir() && recursiveSearch {
				queue = append(queue, fmt.Sprintf("%s\\%s", currentDir, dir.Name()))
			} else if strings.Contains(strings.ToLower(dir.Name()), ".csv") {
				files = append(files, fmt.Sprintf("%s\\%s", currentDir, dir.Name()))
			}
		}
	}

	return files
}

func writeJsonFile[T any](outputDir string, data T) {
	dataByte, err := json.Marshal(data, jsontext.Multiline(true))
	if err != nil {
		log.Fatal("Error during json.Marshal")
	}

	fullPath := fmt.Sprintf("%s\\%s.json", outputDir, time.Now().Format("2006-01-02 150405"))

	err = os.WriteFile(fullPath, dataByte, 0o644)
	if err != nil {
		log.Fatal("Error while saving output file")
	}
}
