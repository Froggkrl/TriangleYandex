package main

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseToInt(sidesStrDirty string, sideInt int) ([]int, error) {
	sidesStrClean := strings.Split(sidesStrDirty, " ")
	if len(sidesStrClean) != 3 {
		fmt.Println("Введите три числа !!!")
		return nil, fmt.Errorf("Неправильно введены числа")
	}

	sidesInt := make([]int, 0, len(sidesStrClean))
	for _, sideStr := range sidesStrClean {
		sideInt, _ = strconv.Atoi(sideStr)
		sidesInt = append(sidesInt, sideInt)
	}
	return sidesInt, nil
}
