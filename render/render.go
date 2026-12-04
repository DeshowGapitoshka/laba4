package render

import (
	"image"
	"image/color"
	"image/png"
	dfs "lr4/DFS"
	"lr4/parser"
	"os"
)

// func RenderFrame(data parser.Data, info parser.Info, state *dfs.State, scale int) *image.RGBA {
// 	rows := len(data.Lines)
// 	cols := len(data.Lines[0])
// 	img := image.NewRGBA(image.Rect(0, 0, cols*scale, rows*scale))

// 	wallColor := color.RGBA{0, 0, 0, 255}          // Стена (черный)
// 	freeColor := color.RGBA{255, 255, 255, 255}    // Не посещен (белый)
// 	visitedColor := color.RGBA{180, 180, 180, 255} // Посещен (серый)
// 	currentColor := color.RGBA{255, 0, 0, 255}     // Текущая (красный)
// 	startColor := color.RGBA{0, 200, 0, 255}       // Старт (зелёный)
// 	exitColor := color.RGBA{0, 0, 255, 255}        // Выход (синий)
// 	pathColor := color.RGBA{255, 150, 0, 255}      // Путь (оранжевый)

// 	for r := 0; r < rows; r++ {
// 		for c := 0; c < cols; c++ {
// 			var col color.RGBA
// 			switch {
// 			case data.Lines[r][c] == 4:
// 				col = wallColor
// 			case state.OnPath[r][c]:
// 				col = pathColor
// 			case state.Current[0] == r && state.Current[1] == c:
// 				col = currentColor
// 			case state.Visited[r][c]:
// 				col = visitedColor
// 			case data.Lines[r][c] == 10:
// 				col = startColor
// 			case data.Lines[r][c] == 9:
// 				col = exitColor
// 			default:
// 				col = freeColor
// 			}
// 			for dy := 0; dy < scale; dy++ {
// 				for dx := 0; dx < scale; dx++ {
// 					img.Set(c*scale+dx, r*scale+dy, col)
// 				}
// 			}
// 		}
// 	}
// 	return img
// }

func SavePNG(img *image.RGBA, path_to_output string) error {
	f, err := os.Create(path_to_output)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func RenderFrame(data parser.Data, info parser.Info, state *dfs.State, scale int, flag bool) *image.RGBA {
	rows := len(data.Lines)
	cols := len(data.Lines[0])
	img := image.NewRGBA(image.Rect(0, 0, cols*scale, rows*scale))

	wallColor := color.RGBA{0, 0, 0, 255}          // Стена (черный)
	freeColor := color.RGBA{255, 255, 255, 255}    // Не посещен (белый)
	visitedColor := color.RGBA{180, 180, 180, 255} // Посещен (серый)
	currentColor := color.RGBA{255, 0, 0, 255}     // Текущая (красный)
	startColor := color.RGBA{0, 200, 0, 255}       // Старт (зелёный)
	exitColor := color.RGBA{0, 0, 255, 255}        // Выход (синий)
	finalColor := color.RGBA{139, 0, 255, 255}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			var col color.RGBA
			switch {
			case data.Lines[r][c] == 4:
				col = wallColor
			case state.Current[0] == r && state.Current[1] == c:
				col = currentColor
			case state.Visited[r][c]:
				col = visitedColor
			case data.Lines[r][c] == 10:
				col = startColor
			case data.Lines[r][c] == 9:
				col = exitColor
			case flag == true && state.OnPath[r][c]:
				col = finalColor
			default:
				col = freeColor
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.Set(c*scale+dx, r*scale+dy, col)
				}
			}
		}
	}
	return img
}
