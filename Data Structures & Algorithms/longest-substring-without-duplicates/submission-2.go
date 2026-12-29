func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]int)
	l, res := 0, 0

	for r := 0; r < len(s); r++ {
		if idx, exists := seen[s[r]]; exists {
			l = max(idx + 1, l)
		}
		seen[s[r]] = r
		res = max(res, r - l + 1)
	}

	return res
}
