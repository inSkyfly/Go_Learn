package main

import (
	"fmt"
	"strconv"
)

// 回文数
func main2() {
	target := 10
	var intStr = int2String(target)
	fmt.Println("转换成字符串的int: ", intStr)
	var revertString = revertString(intStr)
	fmt.Println("反转后的字符串: ", revertString)
	if intStr == revertString {
		fmt.Println("这是一个回文数: ", target)
	} else {
		fmt.Println("这不是一个回文数: ", target)
	}
}

func int2String(i int) string {
	return strconv.Itoa(i)
}

func revertString(str string) string {
	runes := []rune(str)
	for i, j := 0, len(str)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
