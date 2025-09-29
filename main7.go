package main

import (
	"fmt"
	"sort"
)

// 合并区间
func main7() {
	var arr = [][]int{{1, 4}, {0, 2}, {3, 5}}
	resultArr := merge(arr)
	fmt.Println("合并后的数组: ", resultArr)
}

func merge(arr [][]int) [][]int {
	if len(arr) <= 1 {
		return arr
	}

	sort.Slice(arr, func(i, j int) bool {
		return arr[i][0] <= arr[j][0]
	})

	fmt.Println("排序后的数组: ", arr)

	result := [][]int{arr[0]}

	for i := 0; i < len(arr); i++ {
		current := arr[i]
		last := result[len(result)-1]

		if current[0] <= last[1] {
			if current[1] > last[1] {
				last[1] = current[1]
			}
		} else {
			result = append(result, current)
		}
	}
	return result

}
