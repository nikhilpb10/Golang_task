package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

func main() {
	wordMap, err := Read("News.Txt")
	if err != nil {
		fmt.Print("Error: ", err)
	}

	var wg sync.WaitGroup

	wg.Add(3)
	go func() {

		totalWordCount := 0
		for _, count := range wordMap {
			totalWordCount += count
		}
		fmt.Println("\n TotalWordCount = ", totalWordCount)
		wg.Done()
	}()

	go func() {
		file, err := os.Create("WordCount_file")
		if err != nil {
			panic("failed to create file")
		}
		for word, count := range wordMap {
			line := word + ":" + fmt.Sprint(count) + "\n"
			_, err := file.WriteString(line)
			if err != nil {
				panic("failed to write to file")
			}
		}
		defer file.Close()
		wg.Done()
	}()

	go func() {
		defer wg.Done()
		maxcount := 0
		maxword := ""

		for word, count := range wordMap {
			if count > maxcount {
				maxword = word
				maxcount = count
			}
		}
		fmt.Printf("Maximum appearence: %s, count : %d", maxword, maxcount)
	}()
	wg.Wait()

}

func Read(filename string) (map[string]int, error) {
	// _, err := os.Stat(filename)
	// if err != nil {
	// 	panic("file not found")
	// }
	// file, err := os.Open(filename)
	// if err != nil {
	// 	return 0, err
	// }
	// defer file.Close()
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// newData := string(data)
	cleanWord := strings.ReplaceAll(string(data), ".", "")
	words := strings.Fields(cleanWord)

	wordMap := make(map[string]int)

	for _, word := range words {
		wordMap[word]++
	}

	return wordMap, nil

}
