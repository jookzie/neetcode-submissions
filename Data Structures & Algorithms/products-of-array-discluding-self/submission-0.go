func productExceptSelf(nums []int) []int {
	product := make([]int, len(nums))

	product[0] = 1
	for i := 1; i < len(nums); i++ {
		product[i] = product[i-1] * nums[i-1]
	}

	r := 1
	for i := len(nums) - 1; i >= 0; i-- {
		product[i] *= r
		r *= nums[i]
	}

	return product
}
