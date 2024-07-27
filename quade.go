package piscine

import "github.com/01-edu/z01"

func QuadE(x, y int) {
	if x > 0 && y > 0 {
		for i := 1; i <= y; i++ {
			for j := 1; j <= x; j++ {
				if j == 1 {
					if i == 1 {
						z01.PrintRune('A')
					} else if i == y {
						z01.PrintRune('C')
					} else {
						z01.PrintRune('B')
					}
				} else if j == x {
					if i == 1 {
						z01.PrintRune('C')
					} else if i == y {
						z01.PrintRune('A')
					} else {
						z01.PrintRune('B')
					}
				} else {
					if i == 1 || i == y {
						z01.PrintRune('B')
					} else {
						z01.PrintRune(' ')
					}
				}
			}
			z01.PrintRune('\n')
		}
	}
}
