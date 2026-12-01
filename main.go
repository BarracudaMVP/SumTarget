package main

import (
	"fmt"
	"strconv"
)

func searchSum(numbers string, target int, sum int, last int, i int, res string) {
	if i == len(numbers) {
		if sum == target {
			fmt.Printf("Answer is %s = %d\n", res, target)
		}
		return
	}
	n, _ := strconv.Atoi(string(numbers[i]))
	new := last*10 + n
	if last < 0 {
		new = last*10 - n
	}
	searchSum(numbers, target, sum+n, n, i+1, res+"+"+string(numbers[i]))
	searchSum(numbers, target, sum-n, -n, i+1, res+"-"+string(numbers[i]))
	searchSum(numbers, target, sum-last+new, new, i+1, res+""+string(numbers[i]))
}
func main() {
	arg1 := "9876543210"
	arg2 := 200
	first, _ := strconv.Atoi(string(arg1[0]))
	searchSum(arg1, arg2, first, first, 1, string(arg1[0]))
}
