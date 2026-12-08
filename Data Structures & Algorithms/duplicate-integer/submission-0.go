func hasDuplicate(nums []int) bool {
	seen := make(map[int]struct{})

	for _, num := range nums {
		if _, ok := seen[num]; !ok {
			seen[num] = struct{}{}
		} else {
			return true
		}
	}

	return false
}
