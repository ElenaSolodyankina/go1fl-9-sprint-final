package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	r := rand.New(rand.NewSource(time.Now().Unix()))

	s := make([]int, size)

	for i := range s {
		s[i] = r.Int() + 1
	}

	return s
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	maxVals := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		chunk := data[i*chunkSize : (i+1)*chunkSize]

		go func(idx int, s []int) {
			defer wg.Done()
			max := s[0]

			for _, x := range s[1:] {
				if x > max {
					max = x
				}
			}
			maxVals[idx] = max
		}(i, chunk)

	}

	wg.Wait()

	globalMax := maxVals[0]
	for i := 1; i < CHUNKS; i++ {
		if maxVals[i] > globalMax {
			globalMax = maxVals[i]
		}
	}

	return globalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
