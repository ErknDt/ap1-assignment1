package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

func Tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func BuildIndex(titles map[int]string) map[string][]int {
	index := make(map[string][]int)

	for id, title := range titles {
		seen := make(map[string]bool)

		for _, word := range Tokenize(title) {
			if !seen[word] {
				index[word] = append(index[word], id)
				seen[word] = true
			}
		}
	}

	for _, ids := range index {
		sort.Ints(ids)
	}

	return index
}

func Search(index map[string][]int, query string) []int {
	words := Tokenize(query)
	result := []int{}

	if len(words) == 0 {
		return result
	}

	matches := make(map[int]int)

	for _, word := range words {
		for _, id := range index[word] {
			matches[id]++
		}
	}

	for id, count := range matches {
		if count == len(words) {
			result = append(result, id)
		}
	}

	sort.Ints(result)

	return result
}

func TopWords(index map[string][]int, n int) []string {
	result := []string{}

	if n <= 0 {
		return result
	}

	words := []string{}

	for word := range index {
		words = append(words, word)
	}

	sort.Slice(words, func(i, j int) bool {
		a, b := words[i], words[j]

		if len(index[a]) == len(index[b]) {
			return a < b
		}

		return len(index[a]) > len(index[b])
	})

	if n > len(words) {
		n = len(words)
	}

	for _, word := range words[:n] {
		result = append(result, fmt.Sprintf("%s(%d)", word, len(index[word])))
	}

	return result
}

func main() {
	titles := map[int]string{
		1: "Learning Go: Basics and Beyond",
		2: "Concurrency in Go",
		3: "Web Development with Go and Gin",
		4: "Databases for Go Developers",
		5: "Testing Web Applications",
		6: "Go Concurrency Patterns",
	}

	index := BuildIndex(titles)

	fmt.Println("distinct words:", len(index))
	fmt.Printf("index[\"go\"]: %v\n", index["go"])

	for _, query := range []string{"go concurrency", "WEB", "gin, go!", "rust", " "} {
		fmt.Printf("search %q: %v\n", query, Search(index, query))
	}

	fmt.Println("top 4:", TopWords(index, 4))
}
