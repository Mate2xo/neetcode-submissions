func maxArea(heights []int) int {
	leftI, rightI := 0, len(heights)-1
	maxArea := 0

	for leftI < rightI {
		leftH, rightH := heights[leftI], heights[rightI]
		currentArea := min(leftH, rightH) * (rightI - leftI)
		maxArea = max(maxArea, currentArea)

		if leftH < rightH {
			leftI++
		} else {
			rightI--
		}
	}

	return maxArea
}
