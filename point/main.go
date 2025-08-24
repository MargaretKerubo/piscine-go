package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
    points := &point{}

    setPoint(points)

    four := '0' + 4
    two := '0' + 2
    one := '0' + 1

    output := []rune{'x', ' ', '=', ' ', four, two, ',', ' ', 'y', ' ', '=', ' ', two, one, '\n'}
    for _, v := range output {
        z01.PrintRune(v)
    }
}
