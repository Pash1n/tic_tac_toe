package domain

func Evaluate(board Board) int {
	diag1 := board[0][0] + board[1][1] + board[2][2]
	diag2 := board[0][2] + board[1][1] + board[2][0]
	if diag1 == WinSum || diag2 == WinSum {
		return MaxGrade
	} else if diag1 == LoseSum || diag2 == LoseSum {
		return MinGrade
	}
	for i := range 3 {
		hor := board[i][0] + board[i][1] + board[i][2]
		ver := board[0][i] + board[1][i] + board[2][i]
		if hor == WinSum || ver == WinSum {
			return MaxGrade
		} else if hor == LoseSum || ver == LoseSum {
			return MinGrade
		}
	}
	return 0
}

func IsEmptyCells(board Board) bool {
	for i := range 3 {
		for j := range 3 {
			if board[i][j] == Empty {
				return true
			}
		}
	}
	return false
}

func MiniMax(board Board, isX bool, depth, alpha, beta int) int {
	grade := Evaluate(board)
	if grade == MaxGrade {
		return grade - depth
	}
	if grade == MinGrade {
		return grade + depth
	}
	if !IsEmptyCells(board) {
		return 0
	}
	currentPlayer := X
	best := MinInf
	compare := max
	if !isX {
		currentPlayer = O
		best = MaxInf
		compare = min
	}

	for i := range 3 {
		for j := range 3 {
			if board[i][j] == Empty {
				board[i][j] = currentPlayer
				val := MiniMax(board, !isX, depth+1, alpha, beta)
				best = compare(best, val)

				if isX {
					alpha = max(alpha, best)
				} else {
					beta = min(beta, best)
				}

				board[i][j] = Empty

				if beta <= alpha {
					return best
				}
			}
		}
	}
	return best
}

func BestMove(board Board, isX bool) (int, int) {
	row, col := 0, 0
	currentPlayer := X
	other := false
	bestVal := MinInf
	better := func(a, b int) bool {
		return a > b
	}
	if !isX {
		currentPlayer = O
		other = true
		bestVal = MaxInf
		better = func(a, b int) bool {
			return a < b
		}
	}
	for i := range 3 {
		for j := range 3 {
			if board[i][j] == Empty {
				board[i][j] = currentPlayer
				val := MiniMax(board, other, 0, MinInf, MaxInf)
				board[i][j] = Empty
				if better(val, bestVal) {
					bestVal = val
					row, col = i, j
				}
			}
		}
	}
	return row, col
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
