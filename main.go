package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	var sideInt int
	fmt.Println("Введите три стороны треугольника через пробел")

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	sidesStrDirty := strings.TrimSpace(scanner.Text())

	sidesInt, err := ParseToInt(sidesStrDirty, sideInt)
	if err != nil {
		log.Fatal(err)
	}
	result := Logic(sidesInt)
	fmt.Println(result)
}
