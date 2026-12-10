package main

import (
	"math"
	"sort"
)

type Coloring struct {
	Colors []int
	K      int
}

func degreeOrder(g *Graph) []int {
	order := make([]int, g.N)
	for i := range order {
		order[i] = i
	}
	deg := make([]int, g.N)
	for i := 0; i < g.N; i++ {
		for j := 0; j < g.N; j++ {
			if g.Adj[i][j] != 0 {
				deg[i]++
			}
		}
	}
	sort.Slice(order, func(i, j int) bool {
		return deg[order[i]] > deg[order[j]]
	})
	return order
}

func welshPowell(g *Graph) Coloring {
	order := degreeOrder(g)
	colors := make([]int, g.N)
	for i := range colors {
		colors[i] = -1
	}
	for _, v := range order {
		used := make([]bool, g.N)
		for u := 0; u < g.N; u++ {
			if colors[u] != -1 && (g.Adj[v][u] != 0 || g.Adj[u][v] != 0) {
				used[colors[u]] = true
			}
		}
		c := 0
		for c < g.N && used[c] {
			c++
		}
		colors[v] = c
	}
	k := 0
	for _, c := range colors {
		if c > k {
			k = c
		}
	}
	return Coloring{Colors: colors, K: k + 1}
}

func colorableK(g *Graph, k int, order []int, colors []int, idx int) bool {
	if idx == len(order) {
		return true
	}
	v := order[idx]
	for c := 0; c < k; c++ {
		ok := true
		for u := 0; u < g.N; u++ {
			if colors[u] == c && (g.Adj[v][u] != 0 || g.Adj[u][v] != 0) {
				ok = false
				break
			}
		}
		if ok {
			colors[v] = c
			if colorableK(g, k, order, colors, idx+1) {
				return true
			}
			colors[v] = -1
		}
	}
	return false
}

func exactColoring(g *Graph) Coloring {
	order := degreeOrder(g)
	for k := 1; k <= g.N; k++ {
		colors := make([]int, g.N)
		for i := range colors {
			colors[i] = -1
		}
		if colorableK(g, k, order, colors, 0) {
			return Coloring{Colors: colors, K: k}
		}
	}
	colors := make([]int, g.N)
	for i := range colors {
		colors[i] = i
	}
	return Coloring{Colors: colors, K: g.N}
}

func printColoring(name string, c *Coloring) {
	printf("\n%s\n", name)
	printf("Число цветов: %d\n", c.K)
	for i, col := range c.Colors {
		printf("вершина %d -> цвет %d\n", i+1, col)
	}
}

func pos(i, n int, cx, cy, r float64) (float64, float64) {
	angle := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
	return cx + r*math.Cos(angle), cy + r*math.Sin(angle)
}
