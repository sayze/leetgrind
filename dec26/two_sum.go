package dec26

// Time Complexity: O(n) - Single pass through the slice with O(1) average hash map lookups.
// Space Complexity: O(n) - Hash map stores up to n elements in the worst case.
func TwoSum(nums []int, target int) []int {
	lookup := make(map[int]int)
	for idx, val := range nums {
		diff := target - val
		if pos, ok := lookup[diff]; ok {
			return []int{pos, idx}
		}

		lookup[val] = idx
	}

	return nil
}
