func climbStairs(n int) int {
	if n == 1 {
		return 1
	}
	steps := make([]int, n+1)
	steps[1] = 1
	steps[2] = 2

	for step := 3; step <= n; step++ {
		if step%2 == 0 {
			steps[step] += steps[step-1] + 2
		} else {
			steps[step] += steps[step-1] + 1
		}
	}
	return steps[len(steps)-1]
}
