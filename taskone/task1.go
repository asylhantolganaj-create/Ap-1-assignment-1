package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Factorize(n int) string {
	if n < 2 {
		return "no prime factors"
	}
	var parts []string
	for i := 2; i*i <= n; i++ {
		count := 0
		for n%i == 0 {
			n = n / i
			count++
		}
		if count == 1 {
			parts = append(parts, strconv.Itoa(i))
		} else if count > 1 {
			parts = append(parts, strconv.Itoa(i)+"^"+strconv.Itoa(count))
		}
	}
	if n > 1 {
		parts = append(parts, strconv.Itoa(n))
	}
	return strings.Join(parts, " * ")
}

func IsPerfect(n int) bool {
	if n <= 1 {
		return false
	}
	sum := 1
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			sum = sum + i
			if i != n/i {
				sum = sum + n/i
			}
		}
	}
	return sum == n
}

func IsArmstrong(n int) bool {
	if n < 0 {
		return false
	}
	original := n
	k := 0
	temp := n
	if temp == 0 {
		k = 1
	} else {
		for temp > 0 {
			temp = temp / 10
			k++
		}
	}
	sum := 0
	temp = original
	for temp > 0 {
		digit := temp % 10
		power := 1
		for j := 0; j < k; j++ {
			power = power * digit
		}
		sum = sum + power
		temp = temp / 10
	}
	return sum == original
}

func main() {
	nums := []int{360, 97, 1001, 1024, 1}
	for _, n := range nums {
		if n == 1 {
			fmt.Println("1 has no prime factors")
		} else {
			fmt.Printf("%d = %s\n", n, Factorize(n))
		}
	}
	fmt.Print("Perfect numbers up to 10000: ")
	for i := 1; i <= 10000; i++ {
		if IsPerfect(i) {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()
	fmt.Print("Armstrong numbers up to 10000: ")
	for i := 1; i <= 10000; i++ {
		if IsArmstrong(i) {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()
}
