// Dhanusha VeliyannoorUdhayakumar 241ADB049
// Resources used: Claude (Anthropic AI) for explanations and hints, conversations: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558> and <https://claude.ai/share/f1df183a-170a-4ad7-857f-3b35fd67cc5c>; Tour of Go (go.dev/tour)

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
	StudentName    = "Dhanusha"
	StudentSurname = "VeliyannoorUdhayakumar"
	StudentID      = "241ADB049"
)

// AI (Claude): prompt "this is the assignment i want to do give me step by step instructions" Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: the overall order of the work (which function to write first).

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Claude): prompt "I'm learning Go. How do I calculate ceil(sqrt(n)) for an int n, and make sure the result is never less than 4? Please explain the type conversions between int and float64." Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: the int -> float64 -> Sqrt -> Ceil -> int conversion and the "if k < 4" minimum, as shown in the answer.
func ChunkCount(n int) int {
	k := int(math.Ceil(math.Sqrt(float64(n)))) // ceil(sqrt(n))
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (Claude): prompt "In Go, how can I split a slice into exactly k parts, keeping the original order, so that the sizes differ by at most 1 and the bigger parts come first? Explain how len(nums)/k and len(nums)%k help." Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: the base/extra idea and the loop skeleton; I filled in the loop body.
func SplitChunks(nums []int, k int) [][]int {
	base := len(nums) / k  // every chunk gets at least this many
	extra := len(nums) % k // this many chunks get one more
	chunks := make([][]int, 0, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++ // the first 'extra' chunks are one bigger
		}
		chunks = append(chunks, nums[start:start+size])
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// AI (Claude): prompt "Explain how to merge two sorted int slices into one new sorted slice in Go, using two indexes and always taking the smaller front element. Why does this not change the original slices?" Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: the two-index idea, the skeleton and the leftover step; I filled in the loop body.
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
	result = append(result, a[i:]...) // whatever is left in a
	result = append(result, b[j:]...) // whatever is left in b
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (Claude): prompt "If I already have a function MergeTwo(a, b []int) []int, how can I use it to merge a list of sorted chunks ([][]int) into one sorted slice? What happens if some chunks are empty or there are no chunks?" Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: folding each chunk into a running result with MergeTwo; I wrote the loop body.
func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, c := range chunks {
		result = MergeTwo(result, c)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (Claude): prompt "How do I wait for several goroutines to finish in Go using sync.WaitGroup? Why must wg.Add(1) be called before starting the goroutine, and why do we pass the loop variable as a parameter?" Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: the WaitGroup pattern (Add before go, defer Done, Wait after the loop); I added the call to sortFn.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1) // one more goroutine to wait for
		go func(chunk []int) {
			defer wg.Done() // this goroutine is finished
			sortFn(chunk)
		}(c)
	}
	wg.Wait() // wait until every goroutine has called Done
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// AI (Claude): prompt "In Go, why does sorting a sub-slice like nums[0:3] also change nums? How do I make a copy of a slice so the original stays unchanged?" Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: make + copy to protect nums, and the order of steps from the answer.
func ConcurrentSort(nums []int) []int {
	data := make([]int, len(nums))
	copy(data, nums) // work on a copy so nums is not changed
	k := ChunkCount(len(data))
	chunks := SplitChunks(data, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (Claude): prompt "How do I read one integer per line from a string in Go, skip blank lines, remove spaces/tabs/\r, and return an error like "line 3: invalid integer "abc"" with the correct line number?" Link: <https://claude.ai/share/2d033d22-92d5-448d-8282-9914b6aec558>
// I used: the skeleton, i+1 from range as the line number and the fmt.Errorf format; I filled in the loop body.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) // removes spaces, tabs and \r
		if line == "" {
			continue // skip blank lines (they still count for line numbers)
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
