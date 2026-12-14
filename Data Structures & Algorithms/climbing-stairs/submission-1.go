func climbStairs(n int) int {
	if n == 1 {
		return 1
	}
	steps := make([]int, n+1)
	steps[1] = 1
	steps[2] = 2
	for step := 3; step <= n; step++ {
		steps[step] = steps[step-2] + steps[step-1]
	}

	return steps[len(steps)-1]
}
