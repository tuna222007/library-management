package utils

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"uuid"
)

var reader = bufio.NewReader(os.Stdin)

func ReadInput(prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}
func ReadInt(prompt string) int {
	for {
		input := ReadInput(prompt)
		num, err := strconv.Atoi(input)
		if err == nil && num > 0 {
			return num
		}
		fmt.Println("invalid value, must be positive integer")
	}
}
func ClearScreen() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	err := cmd.Run()
	if err != nil {
		fmt.Println("error when clearing screen", err)
	}
}
func ReadNoneEmptyStr(prompt string) string {
	for {
		input := ReadInput(prompt)
		if input != "" {
			return input
		}
		fmt.Println("input must not be null")
	}
}
func GenerateID() string {
	return uuid.New().String()
}
