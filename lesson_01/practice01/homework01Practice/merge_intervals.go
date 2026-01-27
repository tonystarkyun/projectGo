package main

import "sort"

func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return nil
	}
	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] == intervals[j][0] {
			return intervals[i][1] < intervals[j][1]
		}
		return intervals[i][0] < intervals[j][0]
	})
	result := make([][]int, 0, len(intervals))
	result = append(result, []int{intervals[0][0], intervals[0][1]})
	for _, cur := range intervals[1:] {
		last := result[len(result)-1]
		if cur[0] <= last[1] {
			if cur[1] > last[1] {
				last[1] = cur[1]
			}
		} else {
			result = append(result, []int{cur[0], cur[1]})
		}
	}
	return result
}
