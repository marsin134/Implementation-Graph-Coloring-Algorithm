package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func printMenu() {
	fmt.Println("\n========== ПОИСК НЕЗАВИСИМЫХ МНОЖЕСТВ И РАСКРАСКА ГРАФА ==========")
	fmt.Println("1. Демонстрационный пример")
	fmt.Println("2. Жадная раскраска графа")
	fmt.Println("3. Точная минимальная раскраска графа")
	fmt.Println("4. Запустить оба варианта раскраски")
	fmt.Println("5. Создать случайный граф")
	fmt.Println("6. Загрузить граф из файла")
	fmt.Println("7. Ввести граф вручную")
	fmt.Println("8. Запустить автоматические тесты")
	fmt.Println("9. Провести эксперимент на случайных графах")
	fmt.Println("10. Показать матрицу смежности")
	fmt.Println("11. Сохранить результаты программы в файл")
	fmt.Println("12. Графическое изображение графа и раскраски (SVG)")
	fmt.Println("0. Выход")
	fmt.Println("================================================================")
}

func main() {
	reader = bufio.NewReaderSize(os.Stdin, 256)
	rng = rand.New(rand.NewSource(time.Now().UnixNano()))

	var wp, ex Coloring

	var g Graph
	hasGraph := false

	for {
		printMenu()
		choice := readInt("Выберите пункт меню: ", 0, 12)
		switch choice {
		case 1:
			createDemo(&g)
			hasGraph = true
			printGraph(&g)

			start := time.Now()
			wp = welshPowell(&g)
			elapsed := time.Since(start)

			g.Colors = wp.Colors
			g.ColorCount = wp.K

			printColoring("Жадная раскраска", &wp)
			printf("Время выполнения жадной раскраски: %v\n", elapsed)

			start = time.Now()
			ex = exactColoring(&g)
			elapsed = time.Since(start)

			g.Colors = ex.Colors
			g.ColorCount = ex.K

			printColoring("Точная минимальная раскраска", &ex)
			printf("Время выполнения точной минимальной раскраски: %v\n", elapsed)

		case 2:
			if !hasGraph {
				fmt.Println("Сначала создайте или загрузите граф.")
				break
			}

			start := time.Now()
			wp = welshPowell(&g)
			elapsed := time.Since(start)

			g.Colors = wp.Colors
			g.ColorCount = wp.K

			printColoring("Жадная раскраска", &wp)
			printf("Время выполнения жадной раскраски: %v\n", elapsed)

		case 3:
			if !hasGraph {
				fmt.Println("Сначала создайте или загрузите граф.")
				break
			}

			start := time.Now()
			ex = exactColoring(&g)
			elapsed := time.Since(start)

			g.Colors = ex.Colors
			g.ColorCount = ex.K

			printColoring("Точная минимальная раскраска", &ex)
			printf("Время выполнения точной минимальной раскраски: %v\n", elapsed)

		case 4:
			if !hasGraph {
				fmt.Println("Сначала создайте или загрузите граф.")
				break
			}

			start := time.Now()
			wp = welshPowell(&g)
			elapsed := time.Since(start)

			g.Colors = wp.Colors
			g.ColorCount = wp.K

			printColoring("Жадная раскраска", &wp)
			printf("Время выполнения жадной раскраски: %v\n", elapsed)

			start = time.Now()
			ex = exactColoring(&g)
			elapsed = time.Since(start)

			g.Colors = ex.Colors
			g.ColorCount = ex.K
			printColoring("Точная минимальная раскраска", &ex)
			printf("Время выполнения точной минимальной раскраски: %v\n", elapsed)

		case 5:
			randomGraph(&g)
			hasGraph = true
			printGraph(&g)

		case 6:
			fmt.Print("Имя файла: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			if loadGraph(&g, name) {
				hasGraph = true
				printGraph(&g)
			}

		case 7:
			manualGraph(&g)
			hasGraph = true
			printGraph(&g)

		case 8:
			runTests()

		case 9:
			randomExperiment()

		case 10:
			if !hasGraph {
				fmt.Println("Сначала создайте или загрузите граф.")
				break
			}
			printGraph(&g)

		case 11:
			if !hasGraph {
				fmt.Println("Сначала создайте или загрузите граф.")
				break
			}
			fmt.Print("Введите имя выходного файла: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			if name == "" {
				name = "results.txt"
			}
			name = strings.TrimSuffix(name, ".txt") + ".txt"
			name = "output/" + name

			saveProgramResults(&g, name)

		case 12:
			if !hasGraph {
				fmt.Println("Сначала создайте или загрузите граф.")
				break
			}
			if g.Colors == nil {
				wp := welshPowell(&g)
				g.Colors = wp.Colors
				g.ColorCount = wp.K
			}
			fmt.Print("Имя файла SVG: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)

			if name == "" {
				name = "result.svg"
			}

			name = strings.TrimSuffix(name, ".svg") + ".svg"
			name = "resultSVG/" + name

			if err := saveGraphSVG(&g, name); err != nil {
				fmt.Printf("Не удалось сохранить изображение: %v\n", err)
				break
			}
			fmt.Printf("Изображение сохранено в '%s'.\n", name)

		case 0:
			fmt.Println("Завершение программы.")
			return
		}
	}
}
