package main

import "fmt"

// 加一
func main5() {
	arr1 := []int{4, 1, 2, 9}
	var intValue = arr2Int(arr1)
	fmt.Printf("数组转换成int: %d\n", intValue)
	var resultInt = intValue + 1
	fmt.Printf("整数加一后的值: %d\n", resultInt)
	var resultArr = int2Array(resultInt)
	fmt.Println("整数转数组: ", resultArr)
}

func arr2Int(arr []int) int {
	result := 0
	for _, v := range arr {
		result = result*10 + v
	}
	return result
}

func int2Array(num int) []int {
	if num == 0 {
		return []int{0}
	}

	// 处理负数
	isNegative := num < 0
	if isNegative {
		num = -num
	}

	var digits []int

	// 逐位提取数字（从低位到高位）
	for num > 0 {
		digit := num % 10 // 获取最后一位
		digits = append(digits, digit)
		num = num / 10 // 去掉最后一位
	}

	// 反转数组（从高位到低位）
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}

	return digits
}
