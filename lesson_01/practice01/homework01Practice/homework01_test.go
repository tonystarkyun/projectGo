package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestSingleNumber(t *testing.T) {
	got := singleNumber([]int{4, 1, 2, 1, 2})
	if got != 4 {
		t.Fatalf("singleNumber() = %d, want 4", got)
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		in   int
		want bool
	}{
		{121, true},
		{-121, false},
		{10, false},
		{12321, true},
	}
	for _, tt := range tests {
		if got := isPalindrome(tt.in); got != tt.want {
			t.Fatalf("isPalindrome(%d) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestIsValid(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"()[]{}", true},
		{"(]", false},
		{"([)]", false},
		{"{[]}", true},
	}
	for _, tt := range tests {
		if got := isValid(tt.in); got != tt.want {
			t.Fatalf("isValid(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestLongestCommonPrefix(t *testing.T) {
	tests := []struct {
		in   []string
		want string
	}{
		{[]string{"flower", "flow", "flight"}, "fl"},
		{[]string{"dog", "racecar", "car"}, ""},
	}
	for _, tt := range tests {
		if got := longestCommonPrefix(tt.in); got != tt.want {
			t.Fatalf("longestCommonPrefix(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestPlusOne(t *testing.T) {
	tests := []struct {
		in   []int
		want []int
	}{
		{[]int{1, 2, 3}, []int{1, 2, 4}},
		{[]int{9, 9}, []int{1, 0, 0}},
	}
	for _, tt := range tests {
		got := plusOne(append([]int(nil), tt.in...))
		if !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("plusOne(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		in        []int
		wantLen   int
		wantSlice []int
	}{
		{[]int{1, 1, 2}, 2, []int{1, 2}},
		{[]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}, 5, []int{0, 1, 2, 3, 4}},
	}
	for _, tt := range tests {
		data := append([]int(nil), tt.in...)
		gotLen := removeDuplicates(data)
		if gotLen != tt.wantLen {
			t.Fatalf("removeDuplicates(%v) len = %d, want %d", tt.in, gotLen, tt.wantLen)
		}
		if !reflect.DeepEqual(data[:gotLen], tt.wantSlice) {
			t.Fatalf("removeDuplicates(%v) slice = %v, want %v", tt.in, data[:gotLen], tt.wantSlice)
		}
	}
}

func TestMerge(t *testing.T) {
	tests := []struct {
		in   [][]int
		want [][]int
	}{
		{[][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][]int{{1, 6}, {8, 10}, {15, 18}}},
		{[][]int{{1, 4}, {4, 5}}, [][]int{{1, 5}}},
	}
	for _, tt := range tests {
		inCopy := make([][]int, len(tt.in))
		for i := range tt.in {
			inCopy[i] = append([]int(nil), tt.in[i]...)
		}
		got := merge(inCopy)
		if !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("merge(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestTwoSum(t *testing.T) {
	nums := []int{2, 7, 11, 15}
	target := 9
	got := twoSum(nums, target)
	if len(got) != 2 {
		t.Fatalf("twoSum() = %v, want 2 indices", got)
	}
	if got[0] == got[1] || got[0] < 0 || got[1] < 0 || got[0] >= len(nums) || got[1] >= len(nums) {
		t.Fatalf("twoSum() returned invalid indices: %v", got)
	}
	if nums[got[0]]+nums[got[1]] != target {
		t.Fatalf("twoSum() indices %v do not sum to %d", got, target)
	}
}

func ExampleSingleNumber() {
	fmt.Println(singleNumber([]int{4, 1, 2, 1, 2}))
	// Output: 4
}

func ExampleIsPalindrome() {
	fmt.Println(isPalindrome(121))
	fmt.Println(isPalindrome(-121))
	// Output:
	// true
	// false
}

func ExampleIsValid() {
	fmt.Println(isValid("()[]{}"))
	fmt.Println(isValid("([)]"))
	// Output:
	// true
	// false
}

func ExampleLongestCommonPrefix() {
	fmt.Println(longestCommonPrefix([]string{"flower", "flow", "flight"}))
	// Output: fl
}

func ExamplePlusOne() {
	fmt.Println(plusOne([]int{1, 2, 3}))
	fmt.Println(plusOne([]int{9, 9}))
	// Output:
	// [1 2 4]
	// [1 0 0]
}

func ExampleRemoveDuplicates() {
	nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	k := removeDuplicates(nums)
	fmt.Println(k, nums[:k])
	// Output: 5 [0 1 2 3 4]
}

func ExampleMerge() {
	fmt.Println(merge([][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}))
	// Output: [[1 6] [8 10] [15 18]]
}

func ExampleTwoSum() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
	// Output: [0 1]
}
