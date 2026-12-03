func containsNearbyDuplicate(nums []int, k int) bool {
	elements := make(map[int]bool)
	l := 0

	for r := 0; r < len(nums); r++ {
		if r - l > k {
			delete(elements, nums[l])
			l++
		}
		if elements[nums[r]] {
			return true
		}
		elements[nums[r]] = true
	}

	return false
}
