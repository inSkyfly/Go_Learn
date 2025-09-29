package main

import "fmt"

// 两数之和
func main() {
	var nums = []int{3, 3}
	var target = 6
	var resultArr = twoSum(nums, target)
	fmt.Println("符合结果的数组下标: ", resultArr)
}

func twoSum(nums []int, target int) []int {
	for i, v := range nums {
		if v >= target {
			continue
		}
		var syValue = target - v
		for j := i + 1; j < len(nums); j++ {
			var v1 = nums[j]
			if syValue == v1 {
				return []int{i, j}
			}
		}
	}
	return []int{}
}
