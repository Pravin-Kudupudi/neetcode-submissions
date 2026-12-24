func climbStairs(n int) int {
	if n == 1 {
		return 1
	}

	M := [][]int{{1,1}, {1,0}}
	result := pow(M, n)

	return result[0][0]
}

func mult(A, B [][]int) [][]int {
	return [][]int{
		{A[0][0]*B[0][0] + A[0][1]*B[1][0],
		A[0][0]*B[1][0] + A[0][1]*B[1][1]},
		{A[1][0]*B[0][0] + A[1][1]*B[1][0],
		A[1][0]*B[1][0] + A[1][1]*B[1][1]},
	}
}

func pow(M [][]int, p int) [][]int{
	result := [][]int{{1,0}, {0,1}}
	base:= M

	for p > 0 {
		if p % 2 == 1 {
			result = mult(result, base)
		}
		base = mult(base, base)
		p /= 2
	}

	return result
}
