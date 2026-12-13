// Karunasinghege Vilani Viwandi 241ADB128
// Resources used: <ChatGPT(OpenAI) Used for the correctiong syntax errors, Testing, and guidence>

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Vilani"
	StudentSurname = "Viwandi"
	StudentID      = "241ADB128"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// (ChatGPT) : Asks for the guidence for calculating the ceiling of squareroot of n and applying mimimum chunk count of 4. I reviewed the formula tested the code, ask for help in syntaxes and compilation errors.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// used for the syntaxes, and compilation errors.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)

	baseSize := len(nums) / k
	remainder := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		if i < remainder {
			size++
		}

		end := start + size
		chunks[i] = nums[start:end]
		start = end
	}

	return chunks

}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
//I asked for an explanation of merging two sorted slices using two indexes, used to fix errors.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	for i < len(a) {
		result = append(result, a[i])
		i++
	}

	for j < len(b) {
		result = append(result, b[j])
		j++
	}

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
//I asked how to merge multiple sorted chunks by reusing the MergeTwo function. fixed the errors.
func MergeAll(chunks [][]int) []int {
	result := []int{}

	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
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
	if len(nums) == 0 {
		return []int{}
	}

	copiedNums := make([]int, len(nums))
	copy(copiedNums, nums)

	k := ChunkCount(len(copiedNums))
	chunks := SplitChunks(copiedNums, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := []int{}

	for i, line := range lines {
		line = strings.Trim(line, " \t\r")

		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, num)

	}
	return numbers, nil
}
