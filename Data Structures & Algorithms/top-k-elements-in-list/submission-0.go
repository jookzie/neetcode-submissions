import (
	"cmp"
	"slices"
)
type Number struct {
	Number, Frequency int
}
func topKFrequent(nums []int, k int) []int {
	// number, occurence
	top := make(map[int]int, len(nums))

	for _, n := range nums {
		top[n]++
	}

	numbers := make([]Number, 0, len(top))
	for num, freq := range top {
		numbers = append(numbers, Number {
			Number: num,
			Frequency: freq,
		})
	}
	
	slices.SortFunc(numbers, func (a, b Number) int {
		return cmp.Compare(b.Frequency, a.Frequency)
	})

	arr := make([]int, 0, len(numbers))
	for _, n := range numbers {
		arr = append(arr, n.Number)
	}

	return arr[:k]
}