package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var testing = true
var inputFile string

func main() {
	// Get input file as an argument
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run main.go <input file>")
		os.Exit(1)
	}
	inputFile = os.Args[1]
	runningTotal := 0

	chunks := GetChunks()
	for _, chunk := range chunks {
		numbers := getNumbersFromChunk(chunk)
		for _, num := range numbers {
			if CheckIfInvalidId(num) {
				runningTotal += num
			}
		}
	}
	fmt.Println("Final total:", runningTotal)
}

func GetChunks() []string {
	// Read the input file
	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading input file:", err)
		os.Exit(1)
	}

	// should only be one line, split by commas
	lines := strings.Split(string(content), "\n")
	if len(lines) != 1 {
		fmt.Println("Expected one line in input file, got:", len(lines))
		os.Exit(1)
	}
	return strings.Split(lines[0], ",")
}

func getNumbersFromChunk(chunk string) []int {
	// split by dash
	bounds := strings.Split(chunk, "-")

	//11-22 -> [11, 12, 13, ..., 22]
	var numbers []int
	start, err := strconv.Atoi(bounds[0])
	if err != nil {
		fmt.Println("Error converting start to int:", err)
		os.Exit(1)
	}
	end, err := strconv.Atoi(bounds[1])
	if err != nil {
		fmt.Println("Error converting end to int:", err)
		os.Exit(1)
	}
	for i := start; i <= end; i++ {
		numbers = append(numbers, int(i))
	}
	return numbers
}

func CheckIfInvalidId(num int) bool {
	// any number with duplicate digits is invalid i.e. 55, 6464, 123123, etc
	stringNum := strconv.Itoa(num)
	midIndex := len(stringNum) / 2

	if len(stringNum) == 2 {
		if stringNum[0] == stringNum[1] {
			fmt.Println("Found duplicate digits in", stringNum)
			return true
		}
		return false
	} else {
		for i := 0; i < midIndex; i++ {

			// Get the temp string which is going to be used to compare against the remainder of the string
			var tempString string
			if i == 0 {
				tempString = string(stringNum[0])
			} else {
				tempString = stringNum[:i+1]
			}

			// Get the length of the temp string
			lenOfTempString := len(tempString)

			// Get the remainder of the string to compare against
			fullCompareString := stringNum[lenOfTempString:]

			// Check for repetition
			repetitionFound := true
			for len(fullCompareString) > 0 {
				// If slice is longer than the compare string, get out
				if len(fullCompareString) < lenOfTempString {
					repetitionFound = false
					break
				}
				compareString := fullCompareString[:lenOfTempString]
				fullCompareString = fullCompareString[lenOfTempString:]
				if tempString == compareString {
					repetitionFound = true
				} else {
					// No match, get out
					repetitionFound = false
					break
				}
			}

			if repetitionFound {
				fmt.Println("Found duplicate digits in", stringNum)
				return true
			}
		}
		return false
	}
}
