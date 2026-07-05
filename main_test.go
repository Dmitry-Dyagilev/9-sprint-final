package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("expected an empty slice, got the length %d=", len(result))
	}

	sizes := []int{1, 10, 100, 1000}
	for _, size := range sizes {
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("expected %d elements, got the length %d=", size, len(result))
		}
	}
	data := generateRandomElements(1000)
	for i, v := range data {
		if v < 0 {
			t.Errorf("The element at index %d is negative: %d", i, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("the result should be 0, got %d", result)
	}

	result = maximum([]int{3})
	if result != 3 {
		t.Errorf("the result should be 3, got %d", result)
	}

	result = maximum([]int{1, 7, 12, 8, 9})
	if result != 12 {
		t.Errorf("the result should be 12, got %d", result)
	}

	result = maximum([]int{-1, -7, -12, -8, -9})
	if result != -1 {
		t.Errorf("the result should be -1, got %d", result)
	}
}
func TestMaxChunks(t *testing.T) {
	result := maxChunks([]int{})
	if result != 0 {
		t.Errorf("the result should be 0, got %d", result)
	}

	result = maxChunks([]int{3})
	if result != 3 {
		t.Errorf("the result should be 3, got %d", result)
	}

	result = maxChunks([]int{1, 7, 12, 8, 9})
	if result != 12 {
		t.Errorf("the result should be 12, got %d", result)
	}

	result = maxChunks([]int{-1, -7, -12, -8, -9})
	if result != -1 {
		t.Errorf("the result should be -1, got %d", result)
	}
}
