package main

import "fmt"

// 有效的括号
func main3() {
	var s = "[()]"
	var valid = isValid(s)
	fmt.Println("该字符串是否为有效括号: ", valid)
}

func isValid(s string) bool {
	if len(s) == 0 {
		return false
	}

	khMap := map[byte]byte{
		')': '(',
		']': '[',
		'}': '{',
	}

	stack := make([]byte, 0)
	for i := 0; i < len(s); i++ {
		char := s[i]
		if char == '(' || char == '[' || char == '{' {
			stack = append(stack, char)
		} else if char == ')' || char == ']' || char == '}' {
			if len(stack) == 0 || stack[len(stack)-1] != khMap[char] {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			return false
		}
	}
	return len(stack) == 0
}
