package domain

func Evaluate(board Board) int {
	diag1 := board[0][0] + board[1][1] + board[2][2]
	diag2 := board[0][2] + board[1][1] + board[2][0]
	if diag1 == 3 || diag2 == 3 {
		return 10
	} else if diag1 == -3 || diag2 == -3 {
		return -10
	}
	for i := range 3 {
		hor := board[i][0] + board[i][1] + board[i][2]
		ver := board[0][i] + board[1][i] + board[2][i]
		if hor == 3 || ver == 3 {
			return 10
		} else if hor == -3 || ver == -3 {
			return -10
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
	if grade == 10 {
		return grade - depth
	}
	if grade == -10 {
		return grade + depth
	}
	if !IsEmptyCells(board) {
		return 0
	}
	if isX {
		best := -999
		for i := range 3 {
			for j := range 3 {
				if board[i][j] == Empty {
					board[i][j] = X
					best = max(best, MiniMax(board, false, depth+1, alpha, beta))
					alpha = max(alpha, best)
					board[i][j] = Empty

					if beta <= alpha {
						return best
					}
				}
			}
		}
		return best
	} else {
		best := 999
		for i := range 3 {
			for j := range 3 {
				if board[i][j] == Empty {
					board[i][j] = O
					best = min(best, MiniMax(board, true, depth+1, alpha, beta))
					beta = min(beta, best)
					board[i][j] = Empty

					if beta <= alpha {
						return best
					}
				}
			}
		}
		return best
	}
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

func BestMove(board Board, isX bool) (int, int) {
	row, col := 0, 0

	if isX {
		bestVal := -100
		for i := range 3 {
			for j := range 3 {
				if board[i][j] == Empty {
					board[i][j] = X
					val := MiniMax(board, false, 0, -100, 100)
					board[i][j] = Empty
					if val > bestVal {
						bestVal = val
						row, col = i, j
					}
				}
			}
		}
	} else {
		bestVal := 100
		for i := range 3 {
			for j := range 3 {
				if board[i][j] == Empty {
					board[i][j] = O
					val := MiniMax(board, true, 0, -100, 100)
					board[i][j] = Empty
					if val < bestVal {
						bestVal = val
						row, col = i, j
					}
				}
			}
		}
	}
	return row, col
}
