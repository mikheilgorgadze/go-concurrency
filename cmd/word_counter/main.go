package main 

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"sync"
	"time"
)

const ROOT_FOLDER = "data"

func timeExecution(start time.Time, name string) {
	elapsed := time.Since(start)
	fmt.Printf("%s took %s\n", name, elapsed)
}

func countWordsInFile(filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err!=nil {
		return -1, err
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	wordCount := 0
	for scanner.Scan() {
		wordCount++
	}
	return wordCount, nil
}

func countWordsInFileWithChan(filePath string, wordCounts chan int) error {
	file, err := os.Open(filePath)
	if err!=nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	wordCount := 0
	for scanner.Scan() {
		wordCount++
	}

	wordCounts <- wordCount

	return nil
}

func main() {
	defer timeExecution(time.Now(), "Reading files")

	var wg sync.WaitGroup

	dirs , err := os.ReadDir(ROOT_FOLDER)
	if err!=nil {
		log.Fatalln(err.Error())
	}

	countedWords := make(chan int, len(dirs))
	errc := make(chan error, len(dirs))

	for _, dir := range dirs {
		l_dir := dir
		wg.Go(func(){
			path := filepath.Join(ROOT_FOLDER, l_dir.Name())
			err := countWordsInFileWithChan(path, countedWords)
			if err!=nil {
				errc <- err
			}
		})
	}
	wg.Wait()
	close(errc)
	close(countedWords)

	var totalCount int
	for wordCount := range countedWords {
		totalCount += wordCount 
	}

	fmt.Println("Total word count: ", totalCount)


	for err := range errc {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
	}
}
