package main

func singleNumber(nums []int) int {
	counts := make(map[int]int, len(nums))
	for _, n := range nums {
		counts[n]++
	}
	for n, c := range counts {
		if c == 1 {
			return n
		}
	}
	return 0
}
