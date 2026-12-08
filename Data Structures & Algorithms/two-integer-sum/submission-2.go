func twoSum(nums []int, target int) []int {
	diffs := make(map[int]int, len(nums))

	for idxa, n := range nums {
		if idxb, ok := diffs[n]; ok {
			return []int{idxb, idxa}
		}

		diffs[target - n] = idxa
	}

	return []int{}
}