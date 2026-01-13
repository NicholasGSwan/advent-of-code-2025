package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	ERROR = "ERROR"
	EOF   = "EOF"
)

func main() {
	crackCombo("combo.txt")
	crackCombo("testcombo.txt")
}

func crackCombo(filename string) {
	fs, err := os.Open(filename)
	var reader *bufio.Reader
	if check(err) {
		reader = bufio.NewReader(fs)
	} else {
		fmt.Println(ERROR)
		os.Exit(0)
	}

	currNum := 50
	password := 0
	cycle := 0
	for line, err := reader.ReadString('\n'); check(err); {
		was100 := false
		cycle++
		fmt.Printf("Cycle %d \n", cycle)
		adder := 1
		if string(line[0]) == "L" {
			adder = -1
		}
		//fmt.Println(adder)
		line = strings.TrimSpace(line)
		num, err1 := strconv.Atoi(line[1:])

		if num > 99 {
			fmt.Printf("Num is %d \n", num)
			password += num / 100
			num = num % 100
			fmt.Printf("Password is %d \n", password)

		}

		//fmt.Println(line)
		//fmt.Println(num)
		if check(err1) {
			adder = adder * num
		} else {
			fmt.Println(err1.Error())
			os.Exit(0)
		}
		currNum += adder
		fmt.Println(currNum)
		if currNum == 100 {
			was100 = true
		}
		if currNum > 99 {
			fmt.Println("here")
			if currNum-adder != 0 {
				password++
			}
			currNum -= 100

			fmt.Printf("Password is %d \n", password)
		}
		if currNum < 0 {
			if currNum-adder != 0 {
				password++
			}
			currNum += 100

			fmt.Printf("Password is %d \n", password)
		}
		//fmt.Println(currNum)

		if currNum == 0 && !was100 {
			password++
			fmt.Printf("Password is %d \n", password)
		}

		line, err = reader.ReadString('\n')

	}

	fmt.Printf("the password is %d \n", password)
}

func check(err error) bool {
	return err == nil
}
