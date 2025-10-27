package main

import (
	"fmt"
	"os"
	"strconv"
)

func isValid(board [9][9]int, row, col, num int) bool {

	for i := 0; i < 9; i++ {
		if board[row][i] == num || board[i][col] == num {
			return false
		}
	}

	startRow, startCol := (row/3)*3, (col/3)*3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[startRow+i][startCol+j] == num {
				return false
			}
		}
	}
	return true
}

func solve(board *[9][9]int) bool {

	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == 0 {

				for num := 1; num <= 9; num++ {
					if isValid(*board, row, col, num) {

						board[row][col] = num
						if solve(board) {
							return true
						}

						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

func parseInput(args []string) ([9][9]int, error) {
	var board [9][9]int
	for i, rowStr := range args {
		if len(rowStr) != 9 {
			return board, fmt.Errorf("each row must have exactly 9 characters")
		}
		for j, ch := range rowStr {
			if ch == '.' {
				board[i][j] = 0
			} else {
				num, err := strconv.Atoi(string(ch))
				if err != nil || num < 1 || num > 9 {
					return board, fmt.Errorf("invalid character at (%d, %d)", i, j)
				}
				board[i][j] = num
			}
		}
	}
	return board, nil
}

func printBoard(board [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Printf("%d ", board[i][j])
		}
		fmt.Println()
	}
}

func main() {

	args := os.Args[1:]
	if len(args) != 9 {
		fmt.Println("Error")
		return
	}

	board, err := parseInput(args)
	if err != nil {
		fmt.Println("Error")
		return
	}

	if solve(&board) {
		printBoard(board)
	} else {
		fmt.Println("Error")
	}
}
