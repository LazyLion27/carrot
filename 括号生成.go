package carrot

// https://leetcode.cn/problems/generate-parentheses/?envType=problem-list-v2&envId=backtracking

func generateParenthesis(n int) []string {
	leftNum, rightNum := n, n
	result := make([]string, 0)
	var dfs func(cur string, l, r int)
	dfs = func(cur string, l, r int) {
		if l == 0 && r == 0 {
			result = append(result, cur)
			return
		}
		if l == n || l == r {
			dfs(cur+"(", l-1, r)
		}
		if l < r {
			if l == 0 {
				dfs(cur+")", l, r-1)
			} else {
				dfs(cur+")", l, r-1)
				dfs(cur+"(", l-1, r)
			}
		}
	}
	dfs("", leftNum, rightNum)
	return result
}
