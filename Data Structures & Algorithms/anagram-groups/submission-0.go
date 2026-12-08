import "slices"
func groupAnagrams(strs []string) [][]string {
	result := make(map[string][]string, len(strs))

	for _, str := range strs {
		r := []rune(str)
		slices.Sort(r)

		result[string(r)] = append(result[string(r)], str)
	}
 
	out := make([][]string, 0, len(result))
	for _, v := range result {
		out = append(out, v)
	}

	return out
}