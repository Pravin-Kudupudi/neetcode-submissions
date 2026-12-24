func longestConsecutive(nums []int) int {
	seen := make(map[int]struct{})
	for _, v := range nums {
		seen[v] = struct{}{}
	}

	longest := 0
	for n := range seen {
		if _, exists := seen[n - 1]; !exists {
			length := 1
			for {
				if _, exists := seen[n + length]; exists {
					length++
				} else {
					break
				}
			}
			if length > longest {
				longest = length
			}
		}
	}

	return longest
}
