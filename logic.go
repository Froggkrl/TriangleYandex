package main

import "fmt"

func Logic(sidesInt []int) string {
	if sidesInt[0]+sidesInt[1] > sidesInt[2] && sidesInt[0]+sidesInt[2] > sidesInt[1] && sidesInt[2]+sidesInt[1] > sidesInt[0] {
		return fmt.Sprintln("Треугольник существует")
	} else {
		return fmt.Sprintln("Треугольника не существует")
	}
}
