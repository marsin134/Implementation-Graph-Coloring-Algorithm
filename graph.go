package main

import (
	"fmt"
	"math/rand"
)

const maxN = 20

var rng *rand.Rand

type Graph struct {
	N          int
	Adj        [maxN][maxN]int
	Colors     []int
	ColorCount int
}

func initGraph(g *Graph, n int) {
	g.N = n
	for i := 0; i < maxN; i++ {
		for j := 0; j < maxN; j++ {
			g.Adj[i][j] = 0
		}
	}
	g.Colors = nil
	g.ColorCount = 0
}

func printGraph(g *Graph) {
	printf("\nМатрица смежности (%d вершин):\n    ", g.N)
	for j := 0; j < g.N; j++ {
		printf("%3d", j+1)
	}
	printf("\n")
	for i := 0; i < g.N; i++ {
		printf("%3d ", i+1)
		for j := 0; j < g.N; j++ {
			printf("%3d", g.Adj[i][j])
		}
		printf("\n")
	}
}

func manualGraph(g *Graph) {
	n := readInt("Количество вершин (1-20): ", 1, maxN)
	initGraph(g, n)
	fmt.Println("Введите матрицу смежности построчно (только 0 или 1).")
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			x := readInt(fmt.Sprintf("A[%d][%d] = ", i+1, j+1), 0, 1)
			g.Adj[i][j] = x
		}
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if g.Adj[i][j] != g.Adj[j][i] {
				fmt.Println("Предупреждение: матрица несимметрична. Для проверки независимости конфликтом считается ребро в любом направлении.")
				return
			}
		}
	}
}

func randomGraph(g *Graph) {
	n := readInt("Количество вершин (1-20): ", 1, maxN)
	p := readInt("Вероятность ребра в процентах (0-100): ", 0, 100)
	initGraph(g, n)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if rng.Intn(100) < p {
				g.Adj[i][j] = 1
				g.Adj[j][i] = 1
			}
		}
	}
	fmt.Println("Случайный неориентированный граф создан.")
}

func createDemo(g *Graph) {
	edges := [][2]int{{0, 1}, {0, 2}, {1, 2}, {1, 3}, {2, 4}, {3, 4}, {3, 5}}
	initGraph(g, 6)
	for _, e := range edges {
		g.Adj[e[0]][e[1]] = 1
		g.Adj[e[1]][e[0]] = 1
	}
}
