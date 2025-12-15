package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"image_processing/pkg/pipeline"
	"image_processing/pkg/ui"
)

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Concurrent Image Processing Pipeline")

	
	pipeline := pipeline.NewImagePipeline(8)
	pipeline.Start()

	// Create UI
	app := ui.NewImageProcessingUI(pipeline)

	// Run game
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
