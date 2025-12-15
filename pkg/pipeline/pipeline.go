package pipeline

import (
	"sync"
	"time"

	"image_processing/pkg/image"
)

type ImagePipeline struct {
	images              []*image.ImageData
	originalChan        chan *image.ImageData
	grayChan            chan *image.ImageData
	blurChan            chan *image.ImageData
	edgeChan            chan *image.ImageData
	processed           int
	processedMutex      sync.Mutex
	stopChan            chan struct{}
	maxImages           int
	imagesProduced      int
	imagesProducedMutex sync.Mutex
}

func NewImagePipeline(maxImages int) *ImagePipeline {
	return &ImagePipeline{
		originalChan: make(chan *image.ImageData, 10),
		grayChan:     make(chan *image.ImageData, 10),
		blurChan:     make(chan *image.ImageData, 10),
		edgeChan:     make(chan *image.ImageData, 10),
		stopChan:     make(chan struct{}),
		maxImages:    maxImages,
	}
}

func (p *ImagePipeline) Start() {
	go p.imageProducer()
	go p.grayScaleWorker()
	go p.blurWorker()
	go p.edgeDetectionWorker()
}

func (p *ImagePipeline) Stop() {
	close(p.stopChan)
}

func (p *ImagePipeline) imageProducer() {
	ticker := time.NewTicker(500 * time.Millisecond) // Faster production
	defer ticker.Stop()

	for {
		select {
		case <-p.stopChan:
			return
		case <-ticker.C:
			p.imagesProducedMutex.Lock()
			if p.imagesProduced >= p.maxImages {
				p.imagesProducedMutex.Unlock()
				return
			}
			p.imagesProduced++
			p.imagesProducedMutex.Unlock()

			// Create new random image
			img := image.GenerateRandomImage(100, 100)

			// Create image data - position in 4x2 grid (8 positions total)
			col := len(p.images) % 4
			row := len(p.images) / 4
			imageData := image.NewImageData(len(p.images), img, col, row)

			p.images = append(p.images, imageData)
			p.originalChan <- imageData
		}
	}
}

func (p *ImagePipeline) grayScaleWorker() {
	for {
		select {
		case <-p.stopChan:
			return
		case imgData := <-p.originalChan:
			imgData.Lock()

			// Only process if not already processed
			if imgData.GrayDone {
				imgData.Unlock()
				continue
			}

			// Convert to grayscale
			imgData.Image = image.ConvertToGrayscale(imgData.Image)
			imgData.GrayDone = true
			imgData.Unlock()

			time.Sleep(200 * time.Millisecond) // Faster processing
			p.grayChan <- imgData
		}
	}
}

func (p *ImagePipeline) blurWorker() {
	for {
		select {
		case <-p.stopChan:
			return
		case imgData := <-p.grayChan:
			imgData.Lock()

			// Only process if not already processed
			if imgData.BlurDone {
				imgData.Unlock()
				continue
			}

			// Apply blur
			imgData.Image = image.ApplyBlur(imgData.Image)
			imgData.BlurDone = true
			imgData.Unlock()

			time.Sleep(200 * time.Millisecond) // Faster processing
			p.blurChan <- imgData
		}
	}
}

func (p *ImagePipeline) edgeDetectionWorker() {
	for {
		select {
		case <-p.stopChan:
			return
		case imgData := <-p.blurChan:
			imgData.Lock()

			// Only process if not already processed
			if imgData.EdgeDone {
				imgData.Unlock()
				continue
			}

			// Apply edge detection
			imgData.Image = image.ApplyEdgeDetection(imgData.Image)
			imgData.EdgeDone = true
			imgData.Unlock()

			p.processedMutex.Lock()
			p.processed++
			p.processedMutex.Unlock()

			time.Sleep(500 * time.Millisecond) // Faster processing
			p.edgeChan <- imgData
		}
	}
}

func (p *ImagePipeline) GetImages() []*image.ImageData {
	return p.images
}

func (p *ImagePipeline) GetProcessedCount() int {
	p.processedMutex.Lock()
	defer p.processedMutex.Unlock()
	return p.processed
}

func (p *ImagePipeline) ProcessCompletedImages() {
	// Process all completed images in the channel
	for {
		select {
		case imgData := <-p.edgeChan:
			imgData.Lock()
			imgData.Processed = true
			imgData.Unlock()
		default:
			// No more completed images
			return
		}
	}
}

func (p *ImagePipeline) IsFinished() bool {
	p.imagesProducedMutex.Lock()
	defer p.imagesProducedMutex.Unlock()

	// Check if we've produced all images
	return p.imagesProduced >= p.maxImages
}
