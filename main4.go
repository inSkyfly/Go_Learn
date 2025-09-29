package main

import "fmt"

// 最长公共前缀
func main4() {
	// strs := []string{"flower", "flow", "flight"}
	strs := []string{"sl", "sa", "sr"}
	var longCommonP = longCommonPrefix(strs)
	fmt.Println("最长公共前缀: ", longCommonP)
}

func longCommonPrefix(str []string) string {
	if len(str) == 0 {
		return ""
	}
	for i := 0; i < len(str[0]); i++ {
		char := str[0][i]

		for j := 1; j < len(str); j++ {
			if i >= len(str[j]) || str[j][i] != char {
				return str[0][:i]
			}
		}
	}
	return str[0]
}
