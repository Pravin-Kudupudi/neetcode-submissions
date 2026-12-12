func calPoints(operations []string) int {
	res := []int{}
	sum := 0

	for _, o := range operations {
		if o == "+" {
			res = append(res, res[len(res) - 1] + res[len(res) - 2])
			continue
		}
		if o == "D" {
			res = append(res, res[len(res) - 1] * 2)
			continue
		}
		if o == "C" {
			res = res[:len(res) - 1]
			continue
		}
		val, _ := strconv.Atoi(o)
		res = append(res, val)
	}

	for _, n := range res {
		sum += n
	}

	return sum
}
