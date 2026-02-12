package main

import (
	"bufio"
	"fmt"
	"os"
	"src/internal/domain"
	"strconv"
	"strings"
)

func printBoard(board domain.Board) {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			sym := ' '
			switch board[i][j] {
			case domain.X:
				sym = 'X'
			case domain.O:
				sym = 'O'
			case domain.Empty:
				sym = ' '
			}
			fmt.Printf("%c ", sym)
		}
		fmt.Println()
	}
	fmt.Println()
}

func computerMove(board domain.Board) (int, int) {
	bestRow, bestCol := -1, -1
	bestVal := 999

	for i := range 3 {
		for j := range 3 {
			if board[i][j] == domain.Empty {
				board[i][j] = domain.O
				moveVal := domain.MiniMax(board, true, 0, -999, 999)
				board[i][j] = domain.Empty

				if moveVal <= bestVal {
					bestVal = moveVal
					bestRow, bestCol = i, j
				}
			}
		}
	}
	return bestRow, bestCol
}

func playerMove(board domain.Board) (int, int) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Твой ход (строка столбец): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		parts := strings.Split(input, " ")

		if len(parts) != 2 {
			fmt.Println("Введи два числа через пробел")
			continue
		}

		row, err1 := strconv.Atoi(parts[0])
		col, err2 := strconv.Atoi(parts[1])

		if err1 != nil || err2 != nil || row < 0 || row > 2 || col < 0 || col > 2 {
			fmt.Println("Введи числа от 0 до 2")
			continue
		}

		if board[row][col] != domain.Empty {
			fmt.Println("Клетка занята")
			continue
		}

		return row, col
	}
}

func checkGameOver(board domain.Board) string {
	score := domain.Evaluate(board)
	if score == 10 {
		return "X"
	}
	if score == -10 {
		return "O"
	}
	if !domain.IsEmptyCells(board) {
		return "ничья"
	}
	return ""
}

func main() {
	board := domain.Board{
		{domain.Empty, domain.Empty, domain.Empty},
		{domain.Empty, domain.Empty, domain.Empty},
		{domain.Empty, domain.Empty, domain.Empty},
	}

	fmt.Println("КРЕСТИКИ-НОЛИКИ")
	fmt.Println("Ты — X, компьютер — O")
	fmt.Println("Вводи координаты: строка и столбец (0-2)")

	for {
		printBoard(board)

		row, col := playerMove(board)
		board[row][col] = domain.X

		if result := checkGameOver(board); result != "" {
			printBoard(board)
			if result == "X" {
				fmt.Println("Ты выиграл!")
			} else if result == "O" {
				fmt.Println("Компьютер выиграл!")
			} else {
				fmt.Println("Ничья!")
			}
			break
		}

		fmt.Println("Компьютер думает...")
		row, col = computerMove(board)
		if row != -1 {
			board[row][col] = domain.O
			fmt.Printf("Компьютер сходил в %d %d\n", row, col)
		}

		if result := checkGameOver(board); result != "" {
			printBoard(board)
			if result == "X" {
				fmt.Println("Ты выиграл!")
			} else if result == "O" {
				fmt.Println("Компьютер выиграл!")
			} else {
				fmt.Println("Ничья!")
			}
			break
		}
	}
}
