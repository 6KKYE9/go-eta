package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "用法: eta <总数> <已完成>")
		os.Exit(2)
	}
	total, err1 := strconv.Atoi(os.Args[1])
	done, err2 := strconv.Atoi(os.Args[2])
	if err1 != nil || err2 != nil || total <= 0 {
		fmt.Fprintln(os.Stderr, "参数得是正整数")
		os.Exit(1)
	}
	e := NewETA(total)
	fmt.Printf("进度 %d%%  预计还剩 %v\n", e.Pct(done), e.Estimate(done))
}
