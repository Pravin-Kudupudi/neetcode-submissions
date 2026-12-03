func containsNearbyDuplicate(nums []int, k int) bool {
	elements := make(map[int]int)

	for i, ele := range nums {
		var idx, exists = elements[ele]
		if exists && (i - idx) <= k {
			return true
		}
		elements[ele] = i
	}

	return false
}
