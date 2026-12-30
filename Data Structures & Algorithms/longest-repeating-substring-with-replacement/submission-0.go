func characterReplacement(s string, k int) int {
	count := make(map[byte]int)
	l, ans, maxf := 0, 0, 0

	for r := 0; r < len(s); r++ {
		count[s[r]]++
		maxf = max(maxf, count[s[r]])

		for (r - l + 1) - maxf > k {
			count[s[l]]--
			l++
		}

		ans = max(ans, r - l + 1)
	}

	return ans
}
