package interleaving

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInterleaveBasicCases(t *testing.T) {
	t.Run("Two equal length slices", func(t *testing.T) {
		slices := [][]int{{1, 2, 3}, {4, 5, 6}}
		result := Interleave(slices)
		expected := []int{1, 4, 2, 5, 3, 6}
		assert.Equal(t, expected, result)
	})

	t.Run("Three equal length slices", func(t *testing.T) {
		slices := [][]int{{1, 2}, {3, 4}, {5, 6}}
		result := Interleave(slices)
		expected := []int{1, 3, 5, 2, 4, 6}
		assert.Equal(t, expected, result)
	})

	t.Run("Single slice", func(t *testing.T) {
		slices := [][]int{{1, 2, 3, 4, 5}}
		result := Interleave(slices)
		expected := []int{1, 2, 3, 4, 5}
		assert.Equal(t, expected, result)
	})

	t.Run("Empty input", func(t *testing.T) {
		slices := [][]int{}
		result := Interleave(slices)
		expected := []int{}
		assert.Equal(t, expected, result)
	})
}

func TestInterleaveDifferentLengths(t *testing.T) {
	t.Run("First slice longer", func(t *testing.T) {
		slices := [][]int{{1, 2, 3, 4, 5}, {6, 7}, {8}}
		result := Interleave(slices)
		expected := []int{1, 6, 8, 2, 7, 3, 4, 5}
		assert.Equal(t, expected, result)
	})

	t.Run("Second slice longer", func(t *testing.T) {
		slices := [][]int{{1, 2}, {3, 4, 5, 6}, {7}}
		result := Interleave(slices)
		expected := []int{1, 3, 7, 2, 4, 5, 6}
		assert.Equal(t, expected, result)
	})

	t.Run("Middle slice longer", func(t *testing.T) {
		slices := [][]int{{1}, {2, 3, 4, 5}, {6}}
		result := Interleave(slices)
		expected := []int{1, 2, 6, 3, 4, 5}
		assert.Equal(t, expected, result)
	})
}

func TestInterleaveEdgeCases(t *testing.T) {
	t.Run("All empty slices", func(t *testing.T) {
		slices := [][]int{{}, {}, {}}
		result := Interleave(slices)
		expected := []int{}
		assert.Equal(t, expected, result)
	})

	t.Run("Some empty slices mixed with non-empty", func(t *testing.T) {
		slices := [][]int{{}, {1, 2}, {}, {3, 4, 5}, {}}
		result := Interleave(slices)
		expected := []int{1, 3, 2, 4, 5}
		assert.Equal(t, expected, result)
	})

	t.Run("Single element slices", func(t *testing.T) {
		slices := [][]int{{1}, {2}, {3}, {4}}
		result := Interleave(slices)
		expected := []int{1, 2, 3, 4}
		assert.Equal(t, expected, result)
	})

	t.Run("Large numbers", func(t *testing.T) {
		slices := [][]int{{1000, 2000, 3000}, {4000, 5000}}
		result := Interleave(slices)
		expected := []int{1000, 4000, 2000, 5000, 3000}
		assert.Equal(t, expected, result)
	})

	t.Run("Negative numbers", func(t *testing.T) {
		slices := [][]int{{-1, -2, -3}, {-4, -5}}
		result := Interleave(slices)
		expected := []int{-1, -4, -2, -5, -3}
		assert.Equal(t, expected, result)
	})
}

func TestInterleaveComplexCases(t *testing.T) {
	t.Run("Many slices with varying lengths", func(t *testing.T) {
		slices := [][]int{
			{1, 2, 3, 4, 5, 6},
			{7, 8},
			{9, 10, 11, 12},
			{13},
			{14, 15, 16},
		}
		result := Interleave(slices)
		expected := []int{1, 7, 9, 13, 14, 2, 8, 10, 15, 3, 11, 16, 4, 12, 5, 6}
		assert.Equal(t, expected, result)
	})

	t.Run("Alternating empty and non-empty slices", func(t *testing.T) {
		slices := [][]int{{1, 2}, {}, {3, 4}, {}, {5}}
		result := Interleave(slices)
		expected := []int{1, 3, 5, 2, 4}
		assert.Equal(t, expected, result)
	})

	t.Run("One very long slice with short ones", func(t *testing.T) {
		slices := [][]int{{1}, {2}, {3, 4, 5, 6, 7, 8, 9, 10}}
		result := Interleave(slices)
		expected := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		assert.Equal(t, expected, result)
	})
}

func TestInterleaveStressTest(t *testing.T) {
	t.Run("Many slices", func(t *testing.T) {
		slices := make([][]int, 100)
		for i := 0; i < 100; i++ {
			slices[i] = []int{i}
		}
		result := Interleave(slices)
		assert.Equal(t, 100, len(result))

		// Verify first 10 elements are correct
		for i := 0; i < 10; i++ {
			assert.Equal(t, i, result[i])
		}
	})

	t.Run("Large slices", func(t *testing.T) {
		slices := [][]int{
			makeRange(1, 1000),
			makeRange(1001, 2000),
		}
		result := Interleave(slices)
		assert.Equal(t, 2000, len(result))

		// Verify pattern: 1, 1001, 2, 1002, ...
		for i := 0; i < 10; i++ {
			assert.Equal(t, i+1, result[i*2])
			assert.Equal(t, i+1001, result[i*2+1])
		}
	})
}

// Helper function to create a slice with range
func makeRange(start, end int) []int {
	result := make([]int, end-start+1)
	for i := range result {
		result[i] = start + i
	}
	return result
}

func BenchmarkInterleave(b *testing.B) {
	slices := [][]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8},
		{9, 10, 11, 12, 13, 14},
		{15, 16},
	}

	for i := 0; i < b.N; i++ {
		Interleave(slices)
	}
}
