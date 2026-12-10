package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	reader  *bufio.Reader
	logFile *os.File
)

func printf(format string, a ...interface{}) {
	s := fmt.Sprintf(format, a...)
	fmt.Print(s)
	if logFile != nil {
		logFile.WriteString(s)
		logFile.Sync()
	}
}

func readInt(prompt string, min, max int) int {
	for {
		fmt.Print(prompt)
		line, err := reader.ReadString('\n')
		if err != nil {
			os.Exit(0)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		v, err := strconv.Atoi(line)
		if err == nil && v >= min && v <= max {
			return v
		}
		fmt.Printf("Введите целое число от %d до %d.\n", min, max)
	}
}

func printSet(set []int) {
	fmt.Print("{")
	for i, v := range set {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%d", v+1)
	}
	fmt.Print("}")
}
