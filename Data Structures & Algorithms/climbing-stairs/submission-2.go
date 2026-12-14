func climbStairs(n int) int {
	if n == 1 {
		return 1
	}
	tabulation := make([]int, n+1)
	tabulation[1] = 1
	tabulation[2] = 2
	for step := 3; step <= n; step++ {
		tabulation[step] = tabulation[step-2] + tabulation[step-1]
	}

	return tabulation[len(tabulation)-1]
}
