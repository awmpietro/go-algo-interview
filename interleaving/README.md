# Interleaving Streams Exercise

## Problem Description

You are given multiple slices (arrays) of integers and need to implement a function that **interleaves** their elements. Interleaving means taking elements from each slice in a round-robin fashion.

### What is Interleaving?

Interleaving combines multiple sequences by alternating elements from each sequence. For example:
- If you have slices `[1, 2, 3]` and `[4, 5]`, interleaving them produces `[1, 4, 2, 5, 3]`
- Elements are taken from each slice in order, cycling through all slices before starting over

## Requirements

Implement a function with the following signature:

```go
func interleave(slices [][]int) []int
```

### Function Behavior

The function should:
1. Take a slice of integer slices as input
2. Return a single slice containing interleaved elements
3. Handle slices of different lengths gracefully
4. Preserve the relative order of elements within each slice

### Example

**Input:**
```go
slices := [][]int{
    {1, 2, 3},  // First slice
    {4, 5},     // Second slice  
    {6},        // Third slice
    {},         // Fourth slice (empty)
    {7, 8, 9}   // Fifth slice
}
```

**Expected Output:**
```go
[]int{1, 4, 6, 7, 2, 5, 8, 3, 9}
```

### How the Interleaving Works

1. **Round 1:** Take first element from each slice: `1`, `4`, `6`, `(empty)`, `7` → `[1, 4, 6, 7]`
2. **Round 2:** Take second element from each slice: `2`, `5`, `(no element)`, `(empty)`, `8` → `[1, 4, 6, 7, 2, 5, 8]`
3. **Round 3:** Take third element from each slice: `3`, `(no element)`, `(no element)`, `(empty)`, `9` → `[1, 4, 6, 7, 2, 5, 8, 3, 9]`

### Edge Cases to Consider

- **Empty slices:** Should be skipped gracefully
- **Slices of different lengths:** Continue until the longest slice is exhausted
- **Single slice:** Should return the slice as-is
- **All empty slices:** Should return an empty slice
- **Nil input:** Handle appropriately (return empty slice or panic based on your design)

## Evaluation Criteria

Your solution will be evaluated based on:

1. **Correctness:** Does your implementation produce the expected output for all test cases?
2. **Efficiency:** Is your solution optimal in terms of time and space complexity?
3. **Code Quality:** Is your code readable, well-structured, and properly commented?
4. **Edge Case Handling:** Does your solution handle unusual inputs gracefully?
5. **Algorithm Design:** Is your approach logical and efficient?

## Time and Space Complexity Analysis

Consider analyzing your solution's performance:
- **Time Complexity:** O(n × m) where n is the number of slices and m is the length of the longest slice
- **Space Complexity:** O(n × m) for storing the output

## Sample Test Cases

```go
// Test Case 1: Basic interleaving
input := [][]int{{1, 2, 3}, {4, 5}}
expected := []int{1, 4, 2, 5, 3}

// Test Case 2: Different lengths
input := [][]int{{1, 2, 3, 4}, {5, 6}, {7}}
expected := []int{1, 5, 7, 2, 6, 3, 4}

// Test Case 3: Empty slices
input := [][]int{{}, {1}, {2, 3}}
expected := []int{1, 2, 3}

// Test Case 4: Single slice
input := [][]int{{1, 2, 3}}
expected := []int{1, 2, 3}
```

## Tips

1. **Start Simple:** Begin with a basic implementation that works for equal-length slices
2. **Handle Edge Cases:** Don't forget to handle empty slices and different lengths
3. **Test Thoroughly:** Write your own test cases to verify your solution
4. **Optimize:** Look for ways to improve your algorithm's efficiency
5. **Document:** Add comments explaining your approach and reasoning

## Submission

Submit your complete implementation including:
- The `interleave` function
- Any helper functions you create
- Comments explaining your approach
- Any additional test cases you write

Good luck! 🚀