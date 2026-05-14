package main

import (
	"fmt"
	"sort"
)

func main() {

	tasks1 := [][]int{{1, 2}, {2, 4}, {4, 8}}
	fmt.Println("Expected Output1: 8, your Output1:", minimumEffort(tasks1))

}

func minimumEffort(tasks [][]int) int {

	num := 0
	len := len(tasks)
	count := 0

	sort.Slice(tasks, func(a, b int) bool {
		return tasks[a][1] > tasks[b][1]
	})

	for _, task := range tasks {
		num += task[0]
	}

	if num < tasks[0][1] {
		num = tasks[0][1]
	}

	ans := num

	for _, task := range tasks {
		if num >= task[1] {
			fmt.Println(num, task[0])
			num -= task[0]

			count++
		}
	}

	if len == count {
		return ans
	}

	return 0

}
