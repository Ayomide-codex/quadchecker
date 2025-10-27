package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// --- QUAD FUNCTIONS --- //
func quadA(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var res strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if (row == 1 && col == 1) || (row == 1 && col == x) || (row == y && col == 1) || (row == y && col == x) {
				res.WriteRune('o')
			} else if row == 1 || row == y {
				res.WriteRune('-')
			} else if col == 1 || col == x {
				res.WriteRune('|')
			} else {
				res.WriteRune(' ')
			}
		}
		res.WriteRune('\n')
	}
	return res.String()
}

func quadB(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var res strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if row == 1 && col == 1 {
				res.WriteRune('/')
			} else if row == 1 && col == x {
				res.WriteRune('\\')
			} else if row == y && col == 1 {
				res.WriteRune('\\')
			} else if row == y && col == x {
				res.WriteRune('/')
			} else if row == 1 || row == y || col == 1 || col == x {
				res.WriteRune('*')
			} else {
				res.WriteRune(' ')
			}
		}
		res.WriteRune('\n')
	}
	return res.String()
}

func quadC(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var res strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if row == 1 { // Top row
				if col == 1 || col == x {
					res.WriteRune('A')
				} else {
					res.WriteRune('B')
				}
			} else if row == y { // Bottom row
				if col == 1 || col == x {
					res.WriteRune('C')
				} else {
					res.WriteRune('B')
				}
			} else { // Middle rows
				if col == 1 || col == x {
					res.WriteRune('B')
				} else {
					res.WriteRune(' ')
				}
			}
		}
		res.WriteRune('\n')
	}
	return res.String()
}

func quadD(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var res strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if (row == 1 && col == 1) || (row == y && col == 1) {
				res.WriteRune('A')
			} else if (row == 1 && col == x) || (row == y && col == x) {
				res.WriteRune('C')
			} else if row == 1 || row == y {
				res.WriteRune('B')
			} else if col == 1 || col == x {
				res.WriteRune('B')
			} else {
				res.WriteRune(' ')
			}
		}
		res.WriteRune('\n')
	}
	return res.String()
}

func quadE(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var res strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if row == 1 && col == 1 {
				res.WriteRune('A')
			} else if row == 1 && col == x {
				res.WriteRune('C')
			} else if row == y && col == 1 {
				res.WriteRune('C')
			} else if row == y && col == x {
				res.WriteRune('A')
			} else if row == 1 || row == y || col == 1 || col == x {
				res.WriteRune('B')
			} else {
				res.WriteRune(' ')
			}
		}
		res.WriteRune('\n')
	}
	return res.String()
}

// --- HELPER: Detect width and height --- //
func getDimensions(input string) (int, int) {
	lines := strings.Split(strings.TrimRight(input, "\n"), "\n")
	height := len(lines)
	if height == 0 {
		return 0, 0
	}
	width := len(lines[0])
	return width, height
}

// --- MAIN FUNCTION --- //
func main() {
	reader := bufio.NewReader(os.Stdin)
	data, _ := io.ReadAll(reader)
	input := string(data)

	if strings.TrimSpace(input) == "" {
		fmt.Println("Not a quad function")
		return
	}

	x, y := getDimensions(input)
	if x == 0 || y == 0 {
		fmt.Println("Not a quad function")
		return
	}

	quads := map[string]string{
		"quadA": quadA(x, y),
		"quadB": quadB(x, y),
		"quadC": quadC(x, y),
		"quadD": quadD(x, y),
		"quadE": quadE(x, y),
	}

	var matches []string
	for name, pattern := range quads {
		if input == pattern {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", name, x, y))
		}
	}

	if len(matches) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	fmt.Println(strings.Join(matches, " || "))
}
