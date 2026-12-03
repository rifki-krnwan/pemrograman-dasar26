package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	empty   = " "
	playerX = "X"
	playerO = "O"
)

type Board [3][3]string

func newBoard() Board {
	var b Board
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			b[r][c] = empty
		}
	}
	return b
}

func printBoard(b Board) {
	fmt.Println()
	for r := 0; r < 3; r++ {
		fmt.Printf(" %s | %s | %s \n", b[r][0], b[r][1], b[r][2])
		if r < 2 {
			fmt.Println("---+---+---")
		}
	}
	fmt.Println()
}

func checkWin(b Board, p string) bool {
	for i := 0; i < 3; i++ {
		if b[i][0] == p && b[i][1] == p && b[i][2] == p {
			return true
		}
		if b[0][i] == p && b[1][i] == p && b[2][i] == p {
			return true
		}
	}
	if b[0][0] == p && b[1][1] == p && b[2][2] == p {
		return true
	}
	if b[0][2] == p && b[1][1] == p && b[2][0] == p {
		return true
	}
	return false
}

func isBoardFull(b Board) bool {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if b[r][c] == empty {
				return false
			}
		}
	}
	return true
}

func main() {
	board := newBoard()
	current := playerX
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Tic-Tac-Toe Go! Masukkan nomor kotak 1–9 (kiri atas ke kanan bawah).")

	for {
		printBoard(board)
		fmt.Printf("Giliran %s (1-9): ", current)

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		pos, err := strconv.Atoi(input)
		if err != nil || pos < 1 || pos > 9 {
			fmt.Println("Input tidak valid. Masukkan angka 1 sampai 9.")
			continue
		}

		row := (pos - 1) / 3
		col := (pos - 1) % 3

		if board[row][col] != empty {
			fmt.Println("Kotak sudah terisi. Pilih kotak lain.")
			continue
		}

		board[row][col] = current

		if checkWin(board, current) {
			printBoard(board)
			fmt.Printf("Pemain %s menang!\n", current)
			break
		}

		if isBoardFull(board) {
			printBoard(board)
			fmt.Println("Permainan seri!")
			break
		}

		if current == playerX {
			current = playerO
		} else {
			current = playerX
		}
	}
}
