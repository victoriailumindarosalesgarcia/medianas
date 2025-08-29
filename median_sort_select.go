package main

import (
	"fmt"
	"math/rand"
	"time"
)

func partition(a []int, l, r, pivot int) int {
	pv := a[pivot]
	a[pivot], a[r] = a[r], a[pivot]
	store := l
	for i := l; i < r; i++ {
		if a[i] < pv {
			a[i], a[store] = a[store], a[i]
			store++
		}
	}
	a[store], a[r] = a[r], a[store]
	return store
}
func quicksort(a []int, l, r int, rng *rand.Rand) {
	if l >= r {
		return
	}
	pidx := l + rng.Intn(r-l+1)
	pidx = partition(a, l, r, pidx)
	quicksort(a, l, pidx-1, rng)
	quicksort(a, pidx+1, r, rng)
}

func medianSortAndSelect(a []int, rng *rand.Rand) int {
	n := len(a)
	quicksort(a, 0, n-1, rng)
	if n%2 == 1 {
		return a[n/2]
	}
	return a[n/2-1]
}

func main() {
	fmt.Println("Benchmark: Variante 1 (Ordena + Selecciona)")
	exps := []int{20, 21, 22, 23, 24}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for _, p := range exps {
		N := 1 << p
		data := make([]int, N)
		for i := range data {
			data[i] = i
		}
		rand.Shuffle(N, func(i, j int) { data[i], data[j] = data[j], data[i] })

		expected := func(n int) int {
			if n%2 == 1 {
				return n / 2
			}
			return n/2 - 1
		}(N)

		var total time.Duration
		for run := 0; run < 5; run++ {
			copyData := make([]int, len(data))
			copy(copyData, data)
			start := time.Now()
			median := medianSortAndSelect(copyData, rng)
			elapsed := time.Since(start)
			total += elapsed
			if run == 0 {
				fmt.Printf("Mediana calculada: %d | Esperada: %d\n", median, expected)
			}
		}
		avg := float64(total.Milliseconds()) / 5.0
		fmt.Printf("Tamaño 2^%d = %d elementos | Tiempo promedio: %.2f ms\n", p, N, avg)
		fmt.Println("-----------------------------------")
	}
}
