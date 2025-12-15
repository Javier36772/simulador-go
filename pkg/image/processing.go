package image

import (
	"image"
	"image/color"
	"math/rand"
	"time"
)

func GenerateRandomImage(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with random colors
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(rand.Intn(255)),
				G: uint8(rand.Intn(255)),
				B: uint8(rand.Intn(255)),
				A: 255,
			})
		}
	}

	return img
}

func ConvertToGrayscale(img *image.RGBA) *image.RGBA {
	result := image.NewRGBA(img.Bounds())
	bounds := img.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			originalColor := img.RGBAAt(x, y)
			grayValue := uint8((uint32(originalColor.R) + uint32(originalColor.G) + uint32(originalColor.B)) / 3)
			result.Set(x, y, color.RGBA{
				R: grayValue,
				G: grayValue,
				B: grayValue,
				A: 255,
			})
		}
	}

	return result
}

func ApplyBlur(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	result := image.NewRGBA(bounds)

	for y := bounds.Min.Y + 1; y < bounds.Max.Y-1; y++ {
		for x := bounds.Min.X + 1; x < bounds.Max.X-1; x++ {
			var r, g, b uint32
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					c := img.RGBAAt(x+dx, y+dy)
					r += uint32(c.R)
					g += uint32(c.G)
					b += uint32(c.B)
				}
			}
			result.Set(x, y, color.RGBA{
				R: uint8(r / 9),
				G: uint8(g / 9),
				B: uint8(b / 9),
				A: 255,
			})
		}
	}

	return result
}

func ApplyEdgeDetection(img *image.RGBA) *image.RGBA {
	bounds := img.Bounds()
	result := image.NewRGBA(bounds)

	for y := bounds.Min.Y + 1; y < bounds.Max.Y-1; y++ {
		for x := bounds.Min.X + 1; x < bounds.Max.X-1; x++ {
			gx := -int(img.RGBAAt(x-1, y-1).R) +
				-int(img.RGBAAt(x-1, y).R)*2 +
				-int(img.RGBAAt(x-1, y+1).R) +
				int(img.RGBAAt(x+1, y-1).R) +
				int(img.RGBAAt(x+1, y).R)*2 +
				int(img.RGBAAt(x+1, y+1).R)

			gy := -int(img.RGBAAt(x-1, y-1).R) -
				-int(img.RGBAAt(x, y-1).R)*2 -
				-int(img.RGBAAt(x+1, y-1).R) +
				int(img.RGBAAt(x-1, y+1).R) +
				int(img.RGBAAt(x, y+1).R)*2 +
				int(img.RGBAAt(x+1, y+1).R)

			magnitude := uint8((abs(gx) + abs(gy)) / 4)
			result.Set(x, y, color.RGBA{
				R: magnitude,
				G: magnitude,
				B: magnitude,
				A: 255,
			})
		}
	}

	return result
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func ProcessWithDelay(imgData *ImageData, processFunc func(*image.RGBA) *image.RGBA, delay time.Duration, completionFlag *bool) {
	time.Sleep(delay)
	imgData.Lock()
	defer imgData.Unlock()

	imgData.Image = processFunc(imgData.Image)
	*completionFlag = true
}
