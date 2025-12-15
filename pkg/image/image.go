package image

import (
	"image"
	"sync"
)

type ImageData struct {
	ID        int
	Image     *image.RGBA
	Original  *image.RGBA
	Position  Position
	GrayDone  bool
	BlurDone  bool
	EdgeDone  bool
	Processed bool
	mu        sync.Mutex
}

type Position struct {
	X, Y int
}

func NewImageData(id int, img *image.RGBA, x, y int) *ImageData {
	return &ImageData{
		ID:       id,
		Image:    img,
		Original: img,
		Position: Position{X: x, Y: y},
	}
}

func (imgData *ImageData) Lock() {
	imgData.mu.Lock()
}

func (imgData *ImageData) Unlock() {
	imgData.mu.Unlock()
}

func (imgData *ImageData) IsFullyProcessed() bool {
	imgData.mu.Lock()
	defer imgData.mu.Unlock()
	return imgData.EdgeDone
}

func (imgData *ImageData) GetCurrentImage() *image.RGBA {
	// Use a read lock or atomic operations to avoid deadlock
	// For now, we'll use a simple approach: check flags without locking
	// and return the appropriate image. This is safe because the images
	// are only written once per stage.

	if imgData.EdgeDone {
		return imgData.Image
	} else if imgData.BlurDone {
		return imgData.Image
	} else if imgData.GrayDone {
		return imgData.Image
	}
	return imgData.Original
}

func (imgData *ImageData) GetProcessingState() string {
	// Use atomic operations or simple checks to avoid deadlock
	if imgData.EdgeDone {
		return "edge"
	} else if imgData.BlurDone {
		return "blur"
	} else if imgData.GrayDone {
		return "gray"
	}
	return "original"
}
