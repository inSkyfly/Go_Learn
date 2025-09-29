package main

import "fmt"

// 只出现一次的数字
func main1() {
	// test2([]int{4, 1, 2, 1, 2})
	var result = testYiHuo([]int{4, 1, 2, 1, 2})
	fmt.Println("只出现一次的数: ", result)
}

// 原始解题方式
func test2(arr []int) {
	for index, value := range arr {
		fmt.Println("arr i index=", index, ", arr i value:=", value)
		var isEqual bool = false
		for j := 0; j < len(arr); j++ {
			if index != j {
				fmt.Println("arr j index=", j, ", arr j value=", value)
				if value == arr[j] {
					isEqual = true
					break
				}
			}
		}
		if !isEqual {
			fmt.Printf("存在这样的数 index: %d, value: %d", index, arr[index])
			break
		}
	}
}

// 官方解答
func testYiHuo(arr []int) int {
	result := 0
	for i := 0; i < len(arr); i++ {
		result ^= arr[i]
	}
	return result
}
