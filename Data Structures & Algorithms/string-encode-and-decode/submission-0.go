type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	v, _ := json.Marshal(strs)
	return string(v)
}

func (s *Solution) Decode(encoded string) []string {
	output := make([]string, 0, 100)
	_ = json.Unmarshal([]byte(encoded), &output)

	return output 
}
