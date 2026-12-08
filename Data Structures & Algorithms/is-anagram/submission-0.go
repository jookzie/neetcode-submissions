func isAnagram(s string, t string) bool {
	if len(s) != len(t) { return false; }

	length := len(s)

	seen1 := make(map[rune]int, length)
	seen2 := make(map[rune]int, length)

	for _, r := range s {
		seen1[r]++
	}

	for _, r := range t {
		seen2[r]++
	}

	for k, v := range seen1 {
		if seen2[k] != v {
			return false
		}
	}

	return true
}