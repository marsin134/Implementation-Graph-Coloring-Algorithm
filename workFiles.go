package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func saveProgramResults(g *Graph, filename string) {
	f, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Не удалось создать файл '%s'.\n", filename)
		return
	}
	prev := logFile
	logFile = f

	startFirst := time.Now()
	wp := welshPowell(g)
	elapsedFirst := time.Since(startFirst)

	startSecond := time.Now()
	ex := exactColoring(g)
	elapsedSecond := time.Since(startSecond)

	printf("РЕЗУЛЬТАТЫ РАБОТЫ ПРОГРАММЫ\n")
	printf("============================\n")
	printf("Исходный граф:\n")
	printGraph(g)

	printf("\nРезультат пункта 1. Жадная раскраска графа:\n")
	printColoring("Жадная раскраска", &wp)
	printf("Время выполнения жадной раскраски: %v\n", elapsedFirst)

	printf("\nРезультат пункта 2. Точная минимальная раскраска графа:\n")
	printColoring("Точная минимальная раскраска", &ex)
	printf("Время выполнения точной минимальной раскраски: %v\n", elapsedSecond)

	f.Sync()
	f.Close()
	logFile = prev
	fmt.Printf("\nРезультаты успешно сохранены в файл '%s'.\n", filename)
}

func loadGraph(g *Graph, filename string) bool {
	f, err := os.Open(filename)
	if err != nil {
		fmt.Printf("Не удалось открыть файл '%s'.\n", filename)
		return false
	}
	defer f.Close()

	var n int
	if _, err := fmt.Fscanf(f, "%d", &n); err != nil || n < 1 || n > maxN {
		fmt.Println("Некорректный размер графа в файле.")
		return false
	}
	initGraph(g, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			var x int
			if _, err := fmt.Fscanf(f, "%d", &x); err != nil || (x != 0 && x != 1) {
				fmt.Println("Ошибка чтения матрицы смежности.")
				return false
			}
			g.Adj[i][j] = x
		}
	}
	fmt.Printf("Граф успешно загружен из '%s'.\n", filename)
	return true
}

func saveGraphSVG(g *Graph, path string) error {
	const w, h = 800.0, 600.0
	cx, cy := w/2, h/2
	r := 180.0
	palette := []string{
		"#1f77b4", "#ff7f0e", "#2ca02c", "#d62728", "#9467bd",
		"#8c564b", "#e377c2", "#7f7f7f", "#bcbd22", "#17becf",
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg width="%.0f" height="%.0f" xmlns="http://www.w3.org/2000/svg">`, w, h))
	b.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	b.WriteString(fmt.Sprintf(`<text x="%.0f" y="30" text-anchor="middle" font-size="18" fill="#0d0d0d" font-family="Arial,sans-serif">Граф (%d вершин)</text>`, cx, g.N))
	if g.ColorCount > 0 {
		b.WriteString(fmt.Sprintf(`<text x="%.0f" y="55" text-anchor="middle" font-size="14" fill="#565656" font-family="Arial,sans-serif">Цветов: %d</text>`, cx, g.ColorCount))
	}

	for i := 0; i < g.N; i++ {
		xi, yi := pos(i, g.N, cx, cy, r)
		for j := i + 1; j < g.N; j++ {
			if g.Adj[i][j] != 0 || g.Adj[j][i] != 0 {
				xj, yj := pos(j, g.N, cx, cy, r)
				b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#999999" stroke-width="1.5"/>`, xi, yi, xj, yj))
			}
		}
	}

	for i := 0; i < g.N; i++ {
		x, y := pos(i, g.N, cx, cy, r)
		color := "#cccccc"
		if g.Colors != nil && i < len(g.Colors) {
			color = palette[g.Colors[i]%len(palette)]
		}
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="18" fill="%s" stroke="#000000" stroke-width="2"/>`, x, y, color))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="middle" dy="0.35em" font-size="14" fill="#000000" font-family="Arial,sans-serif">%d</text>`, x, y, i+1))
	}
	b.WriteString(`</svg>`)
	return os.WriteFile(path, []byte(b.String()), 0644)
}
