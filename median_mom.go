package main

import (
	"fmt"
	"math/rand"
	"time"
)

func partition3(a []int, l, r, pivotIdx int) (int, int) {
	pv := a[pivotIdx]
	a[pivotIdx], a[r] = a[r], a[pivotIdx]
	i, lt, gt := l, l, r
	for i <= gt {
		if a[i] < pv {
			a[i], a[lt] = a[lt], a[i]
			i++
			lt++
		} else if a[i] > pv {
			a[i], a[gt] = a[gt], a[i]
			gt--
		} else {
			i++
		}
	}
	return lt, gt
}

// ---------- Insertion sort ----------
func insertionSortRange(a []int, l, r int) {
	for i := l + 1; i <= r; i++ {
		key := a[i]
		j := i - 1
		for j >= l && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}

func getMoMPivot(a []int, l, r int) int {
	n := r - l + 1
	if n <= 5 {
		insertionSortRange(a, l, r)
		return l + (n-1)/2
	}
	meds := []int{}
	fullGroups := n / 5
	for g := 0; g < fullGroups; g++ {
		s := l + g*5
		e := s + 4
		insertionSortRange(a, s, e)
		meds = append(meds, a[s+2])
	}
	if n%5 != 0 {
		s := l + fullGroups*5
		e := r
		insertionSortRange(a, s, e)
		meds = append(meds, a[s+(e-s)/2])
	}
	mid := (len(meds) - 1) / 2
	momVal := selectKthMoM(meds, 0, len(meds)-1, mid)
	for i := l; i <= r; i++ {
		if a[i] == momVal {
			return i
		}
	}
	return l
}

func selectKthMoM(a []int, l, r, k int) int {
	for {
		if l == r {
			return a[l]
		}
		pidx := getMoMPivot(a, l, r)
		lt, gt := partition3(a, l, r, pidx)
		if k < lt {
			r = lt - 1
		} else if k > gt {
			l = gt + 1
		} else {
			return a[k]
		}
	}
}

func medianMoM(a []int) int {
	k := (len(a) - 1) / 2
	return selectKthMoM(a, 0, len(a)-1, k)
}

func main() {
	fmt.Println("Benchmark: Variante 3 (Mediana de Medianas)")
	exps := []int{20, 21, 22, 23, 24}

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
			median := medianMoM(copyData)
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
