package carrot

func permute(nums []int) [][]int {
	ret := make([][]int, 0)
	var dfs func(cur []int, visited []bool)
	visited := make([]bool, len(nums))
	dfs = func(cur []int, visited []bool) {
		if len(cur) == len(nums) {
			ret = append(ret, cur)
		}
		for i := 0; i < len(nums); i++ {
			if visited[i] {
				continue
			} else {
				visited[i] = true
				dfs(append(cur, nums[i]), visited)
				visited[i] = false
			}
		}
	}
	dfs([]int{}, visited)
	return ret
}
