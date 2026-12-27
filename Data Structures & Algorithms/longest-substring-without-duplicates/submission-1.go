func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]int)
	l, ans := 0, 0

	for i := 0; i < len(s); i++ {
		if idx, exists := seen[s[i]]; exists {
			l = max(idx + 1, l)
		}
		seen[s[i]] = i
		ans = max(ans, (i - l) + 1)
	}

	return ans
}
