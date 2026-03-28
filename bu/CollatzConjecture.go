package main

import (
	"fmt"
	"math"
	"strings"
)

func GetCollatz(testednumber int) (int, []int, error) {
	if testednumber < 1 {
		return 0, nil, fmt.Errorf("Invalid, %d is lower than 1", testednumber)
	}
	path := []int{testednumber}
	for testednumber != 1 {
		if testednumber%2 == 0 {
			testednumber /= 2
		} else {
			testednumber = testednumber*3 + 1
		}
		path = append(path, testednumber)
	}
	return len(path) - 1, path, nil
}
func FormatPath(path []int) string {
	var bob strings.Builder
	bob.WriteString(fmt.Sprintf("%d", path[0]))
	for i := 1; i < len(path); i++ {
		bob.WriteString(fmt.Sprintf(" → %d", path[i]))
	}
	return bob.String()
}
func Spacer(basenum int) string {
	numlen := len(fmt.Sprintf("%d", basenum))
	spacedout := strings.Repeat(" ", 3)
	if numlen > 1 {
		spacedout = strings.Repeat(" ", 2+numlen)
	}
	return spacedout
}
func main() {
	fmt.Println("The Collatz Conjecture suggests that every positive number will eventually become 1,\nif you triple and add 1 to it in case it's odd, or divide it by 2 if it's even.\nLet's review some examples:")
	lowestdepth, lowestdepthindex, highestdepth, highestdepthindex, count := math.MaxInt, 0, -1, 0, 0
	for n := 0; n <= 10; n++ {
		count++
		depth, path, err := GetCollatz(n)
		if err != nil {
			fmt.Printf("%d. Error for %d: %v\n", count, n, err)
		} else {
			if depth < lowestdepth {
				lowestdepth = depth
				lowestdepthindex = n
			}
			if depth > highestdepth {
				highestdepth = depth
				highestdepthindex = n
			}
			space := Spacer(n)
			fmt.Printf("%d. Depth for %d: %d\n%sPath for %d: ", n, n, depth, space, n)
			fmt.Println(FormatPath(path))
		}
	}
	fmt.Printf("\nShortest path: %d for number %d\nLongest path: %d for number %d\n", lowestdepth, lowestdepthindex, highestdepth, highestdepthindex)

}

// cd C:\Projects\Bootcamp\Go\CollatzConjecture

// go build CollatzConjecture.go && cls && CollatzConjecture
