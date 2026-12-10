package main

import (
	"fmt"
	"time"
)

var expectedColors = []int{1, 3, 2, 2, 3, 2, 3, 2, 3, 2}

func isValidColoring(g *Graph, colors []int) bool {
	for i := 0; i < g.N; i++ {
		for j := i + 1; j < g.N; j++ {
			if (g.Adj[i][j] != 0 || g.Adj[j][i] != 0) && colors[i] == colors[j] {
				return false
			}
		}
	}
	return true
}

func runTests() {
	passed := 0
	total := len(expectedColors)
	fmt.Println("\nАвтоматические тесты раскраски графа:")

	for i := 1; i <= total; i++ {
		path := fmt.Sprintf("tests/%d.txt", i)
		var g Graph
		if !loadGraph(&g, path) {
			fmt.Printf("Тест %d: не удалось загрузить %s\n", i, path)
			continue
		}

		startFirst := time.Now()
		wp := welshPowell(&g)
		elapsedFirst := time.Since(startFirst)

		startSecond := time.Now()
		ex := exactColoring(&g)
		elapsedSecond := time.Since(startSecond)

		wpValid := isValidColoring(&g, wp.Colors)
		exValid := isValidColoring(&g, ex.Colors)
		expected := expectedColors[i-1]

		ok := exValid && ex.K == expected && wpValid && wp.K >= ex.K
		status := "ПРОЙДЕН"
		if !ok {
			status = "ОШИБКА"
		}
		if ok {
			passed++
		}

		fmt.Printf("Тест %d: %s\n", i, status)
		fmt.Printf("  файл: %s, вершин: %d\n", path, g.N)
		fmt.Printf("  точное число цветов: %d (ожидается %d)\n", ex.K, expected)
		fmt.Printf("  жадная раскраска: %d цветов, валидно: %v\n", wp.K, wpValid)
		fmt.Printf("  время выполнения жадной раскраски: %v\n", elapsedFirst)
		fmt.Printf("  точная раскраска: %d цветов, валидно: %v\n", ex.K, exValid)
		fmt.Printf("  время выполнения точной раскраски: %v\n", elapsedSecond)

	}
	fmt.Printf("Итого пройдено тестов: %d из %d.\n", passed, total)
}

func randomExperiment() {
	n := readInt("Количество вершин (1-20): ", 1, maxN)
	p := readInt("Вероятность ребра (0-100%): ", 0, 100)
	runs := readInt("Количество запусков (1-100): ", 1, 100)
	start := time.Now()
	var totalSets uint64
	for run := 0; run < runs; run++ {
		var g Graph
		initGraph(&g, n)
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				if rng.Intn(100) < p {
					g.Adj[i][j] = 1
					g.Adj[j][i] = 1
				}
			}
		}

		start := time.Now()
		wp := welshPowell(&g)
		elapsed := time.Since(start)

		g.Colors = wp.Colors
		g.ColorCount = wp.K
		printColoring("Жадная раскраска", &wp)
		printf("Время выполнения жадной раскраски: %v\n", elapsed)

		start = time.Now()
		ex := exactColoring(&g)
		elapsed = time.Since(start)

		g.Colors = ex.Colors
		g.ColorCount = ex.K
		printColoring("Точная минимальная раскраска", &ex)
		printf("Время выполнения точной минимальной раскраски: %v\n", elapsed)

		printf("===============================================================\n")
	}

	fmt.Println("\nЭксперимент завершён.")
	fmt.Printf("Запусков: %d\n", runs)
	fmt.Printf("Среднее число независимых множеств: %.2f\n", float64(totalSets)/float64(runs))
	fmt.Printf("Общее время: %.6f сек.\n", time.Since(start).Seconds())
}
