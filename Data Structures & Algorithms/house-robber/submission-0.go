func rob(nums []int) int {
	memo := make([]int, len(nums))
	for i := range len(nums) {
		memo[i] = -1
	}

	var dfs func(i int) int
	dfs = func(i int) int {
		if i > len(nums)-1 {
			return 0
		}

		if memo[i] == -1 {
			rob := nums[i] + dfs(i+2)
			skip := dfs(i + 1)
			memo[i] = max(rob, skip)
		}

		return memo[i]
	}

	return dfs(0)
}
