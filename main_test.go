package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	size := 0
	result := generateRandomElements(size)
	if len(result) != 0 {
		t.Errorf("Expected 0, got %d", len(result))
	}

	size = -1
	result = generateRandomElements(size)
	if len(result) != 0 {
		t.Errorf("Expected 0, got %d", len(result))
	}

	size = 100
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("Expected %d, got %d", size, len(result))
	}
	for i := range result {
		if result[i] <= 0 {
			t.Fatalf("Expected only positive numbers, got non-positive number")
		}
	}
}

func TestMaximum(t *testing.T) {
	s := []int{}
	result := maximum(s)
	if result != 0 {
		t.Errorf("Expected 0, got %d", result)
	}

	s = []int{0}
	result = maximum(s)
	if result != 0 {
		t.Errorf("Expected 0, got %d", result)
	}

	s = []int{15}
	result = maximum(s)
	if result != 15 {
		t.Errorf("Expected 15, got %d", result)
	}

	s = []int{1, 3, 5, 11}
	result = maximum(s)
	if result != 11 {
		t.Errorf("Expected 11, got %d", result)
	}
}
