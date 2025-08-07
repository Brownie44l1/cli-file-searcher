package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"strings"
)

func searchFile (filePath, searchTerm string, resultsChan chan <- string) {
	file, err := os.Open(filePath)
	if err != nil {
		return 
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 1

	for scanner.Scan() {
		if strings.Contains(scanner.Text(), searchTerm) {
			resultsChan <- fmt.Sprintf("Found '%s' in %s on line %d", searchTerm, filePath, lineNum)
		}
		lineNum++
	}
}

func worker (paths <- chan string, searchTerm string, resultsChan chan <- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for path := range paths {
		searchFile(path, searchTerm, resultsChan)
	}
}

func main () {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <directory> <search_term>")
		os.Exit(1)
	}

	rootPath := os.Args[1]
	searchTerm := os.Args[2]

	numWorkers := runtime.NumCPU()

	pathsChan := make(chan string)
	resultsChan := make(chan string)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(pathsChan, searchTerm, resultsChan, &wg)
	}

	go func () {
		err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error accessing path %s: %v\n", path, err)
				return nil
			}
			if !info.IsDir() {  
				pathsChan <- path
			}
			return nil
		}) 
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error walking the path %s: %v\n", rootPath, err)
		}
		close(pathsChan)
	}()

	go func () {
		wg.Wait()
		close(resultsChan)
	}()

	for result := range resultsChan {
		fmt.Println(result)
	}
}