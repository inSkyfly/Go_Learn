package main

import "fmt"

// 删除有序数组中的重复项
func main6() {
	nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	var len = removeDuplicates(nums)
	fmt.Println("长度：", len)
}

// nums = [0,0,1,1,1,2,2,3,3,4]
func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	slow := 0

	for fast := slow + 1; fast < len(nums); fast++ {
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast]
		}
	}
	return slow + 1
}
