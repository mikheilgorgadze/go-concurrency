package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/image/draw"
)

type Task struct {
	InputPath, OutputPath string
}

func processImage(inputPath, outputPath string) error {
	input, err := os.Open(inputPath)
	if err!=nil {
		return fmt.Errorf("Error occured during opening file: %s\n", err.Error())
	}
	defer func() {
		if err := input.Close(); err!=nil {
			err = fmt.Errorf("file.Close() error: %w", err)
		}
	}()

	output, err := os.Create(outputPath)
	if err!=nil {
		return fmt.Errorf("Error occured during creating file: %s\n", err.Error())
	}
	defer func() {
		if err := output.Close(); err!=nil {
			err = fmt.Errorf("file.Close() error: %w", err)
		}
	}()


	if err := makeThumbnail(input, output, 640); err!=nil {
		return fmt.Errorf("Error occured while resizing image: %s\n", err.Error())
	}

	return nil
}

func makeThumbnail(input io.Reader, output io.Writer, maxWidth int) (error) {
	src, _, err := image.Decode(input)
	if err!=nil {
		return err
	}

	originalWidth, originalHeight := src.Bounds().Max.X, src.Bounds().Max.Y
	ratio := float64(originalWidth) / float64(originalHeight)

	newWidth, newHeight := maxWidth, int(float64(maxWidth) / ratio)

	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)

	err = jpeg.Encode(output, dst, nil);
	if err!=nil {
		return err
	}

	return nil
}


func main() {
	inputDir := "./test_images"
	outputDir := "./resized_images"

	if err := os.MkdirAll(outputDir, 0755); err!=nil {
		log.Fatalf("Failed to create output directory %s: %v", outputDir, err)
	}

	entries, err := os.ReadDir(inputDir)
	if err!=nil {
		log.Fatalf("Error occured while reading images directory: %s\n", err.Error())
	}

	const NUM_JOBS = 20

	var wg sync.WaitGroup
	jobs := make(chan Task, 200)

	for range NUM_JOBS {
		wg.Go(func(){
			for job := range jobs {
				log.Printf("Processing file: %s\n", job.InputPath)
				if err := processImage(job.InputPath, job.OutputPath); err!=nil {
					log.Fatalf("Failed processing image %s: %v\n", job.InputPath, err)
				}
			}		
		})
	}

	go func() {
		for i, entry := range entries {
			if !entry.IsDir() {
				inputPath := filepath.Join(inputDir, entry.Name())
				outputPath  := filepath.Join(outputDir, fmt.Sprintf("resized_image-%d", i))
				task := Task{InputPath: inputPath, OutputPath: outputPath}
				jobs <- task
			}
		}
		close(jobs)
	}()


	wg.Wait()
	
}
