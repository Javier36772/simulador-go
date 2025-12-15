package ui

import (
	"image/color"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"image_processing/pkg/pipeline"
)

const (
	screenWidth  = 800
	screenHeight = 600
	imageSize    = 100
	gridCols     = 4
	gridRows     = 2
)

type ImageProcessingUI struct {
	pipeline       *pipeline.ImagePipeline
	finishedFrames int
}

func NewImageProcessingUI(pipeline *pipeline.ImagePipeline) *ImageProcessingUI {
	return &ImageProcessingUI{
		pipeline:       pipeline,
		finishedFrames: 0,
	}
}

func (ui *ImageProcessingUI) Update() error {
	ui.pipeline.ProcessCompletedImages()

	// Exit when all images are processed (wait longer to ensure all processing is complete)
	if ui.pipeline.IsFinished() {
		ui.finishedFrames++
		if ui.finishedFrames >= 300 { // Wait ~5 seconds at 60 FPS to ensure all images are processed
			os.Exit(0)
		}
	} else {
		ui.finishedFrames = 0 // Reset if not finished
	}

	return nil
}

func (ui *ImageProcessingUI) Draw(screen *ebiten.Image) {
	// Draw grid background
	for i := 0; i < gridCols; i++ {
		for j := 0; j < gridRows; j++ {
			x := i*(imageSize+20) + 50
			y := j*(imageSize+20) + 50
			ebitenutil.DrawRect(screen, float64(x), float64(y),
				imageSize, imageSize, color.RGBA{R: 200, G: 200, B: 200, A: 255})
		}
	}

	// Draw images
	for _, imgData := range ui.pipeline.GetImages() {
		imgData.Lock()
		x := imgData.Position.X*(imageSize+20) + 50
		y := imgData.Position.Y*(imageSize+20) + 50

		// Draw a solid background first
		ebitenutil.DrawRect(screen, float64(x), float64(y),
			imageSize, imageSize, color.RGBA{R: 255, G: 255, B: 255, A: 255})

		// Draw image - show actual image colors
		drawImage := imgData.GetCurrentImage()

		for py := 0; py < imageSize; py += 2 {
			for px := 0; px < imageSize; px += 2 {
				// Sample a pixel from the image and draw a small rectangle
				sampleX := px
				sampleY := py
				if sampleX < drawImage.Bounds().Dx() && sampleY < drawImage.Bounds().Dy() {
					pixelColor := drawImage.RGBAAt(sampleX, sampleY)
					ebitenutil.DrawRect(screen,
						float64(x+px), float64(y+py), 2, 2, pixelColor)
				}
			}
		}

		// Draw border to indicate processing state
		state := imgData.GetProcessingState()
		var borderColor color.RGBA
		switch state {
		case "edge":
			borderColor = color.RGBA{R: 0, G: 255, B: 0, A: 255} // Green for fully processed
		case "blur":
			borderColor = color.RGBA{R: 0, G: 128, B: 255, A: 255} // Blue for blurred
		case "gray":
			borderColor = color.RGBA{R: 255, G: 255, B: 0, A: 255} // Yellow for grayscale
		default:
			borderColor = color.RGBA{R: 255, G: 0, B: 0, A: 255} // Red for original
		}

		ebitenutil.DrawRect(screen, float64(x)-2, float64(y)-2,
			imageSize+4, 4, borderColor) // Top border
		ebitenutil.DrawRect(screen, float64(x)-2, float64(y)+imageSize,
			imageSize+4, 4, borderColor) // Bottom border
		ebitenutil.DrawRect(screen, float64(x)-2, float64(y)-2,
			4, imageSize+4, borderColor) // Left border
		ebitenutil.DrawRect(screen, float64(x)+imageSize, float64(y)-2,
			4, imageSize+4, borderColor) // Right border

		imgData.Unlock()
	}

	// Draw stats
	processed := ui.pipeline.GetProcessedCount()
	images := len(ui.pipeline.GetImages())
	ebitenutil.DebugPrint(screen, "Images: "+string(rune(images))+" Processed: "+string(rune(processed)))
}

func (ui *ImageProcessingUI) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
