// Tanishq Parashar 241ADB173
// Resources used: <every AI tool, website and book you used; details in comments where you used them>
//https://www.geeksforgeeks.org/dsa/merge-sort/, used for grade 6-7
//https://gobyexample.com/goroutines, used for the grade 8 part
//https://www.programiz.com/dsa/merge-sort
//https://go.dev/blog/pipelines?utm_source=chatgpt.com


package main

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Tanishq"
	StudentSurname = "Parashar"
	StudentID      = "241ADB173"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	chunks := int(math.Ceil(math.Sqrt(float64(n))))
	if chunks < 4 {
		return 4
	}
	return chunks
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, 0, k)

	baseSize := len(nums) / k
	extra := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}

		end := start + size
		chunks = append(chunks, nums[start:end])
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i := 0
	j := 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	result := chunks[0]

	for i := 1; i < len(chunks); i++ {
		result = MergeTwo(result, chunks[i])
	}

	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	copyNums := make([]int, len(nums))
	copy(copyNums, nums)

	k := ChunkCount(len(copyNums))
	chunks := SplitChunks(copyNums, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var numbers []int

	scanner := bufio.NewScanner(strings.NewReader(text))
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++

		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		value, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d", lineNumber)
		}

		numbers = append(numbers, value)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return numbers, nil
}
