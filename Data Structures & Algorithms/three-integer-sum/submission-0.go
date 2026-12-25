func threeSum(nums []int) [][]int {
	res := [][]int{}
	sort.Ints(nums)

	for i := 0; i < len(nums); i++ {
		a := nums[i]
		if a > 0 {
			break
		}
		if i > 0 && a == nums[i - 1] {
			continue
		}

		l, r := i + 1, len(nums) - 1
		for l < r {
			target := a + nums[l] + nums[r]
			if target > 0 {
				r--
			} else if target < 0 {
				l++
			} else {
				res = append(res, []int{a, nums[l], nums[r]})
				r--
				l++
				for l < r && nums[l] == nums[l - 1]{
					l++
				}
			}
		}
	}
	return res
}
