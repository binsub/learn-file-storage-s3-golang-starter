package tools

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"github.com/jung-kurt/gofpdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// ImageToPDFConverter converts images (JPEG, PNG) to PDF
type ImageToPDFConverter struct{}

func (c *ImageToPDFConverter) Name() string {
	return "image-to-pdf"
}

func (c *ImageToPDFConverter) Description() string {
	return "Convert multiple images (JPEG, PNG) into a single PDF document"
}

func (c *ImageToPDFConverter) SupportedInputTypes() []string {
	return []string{"image/jpeg", "image/png", "image/jpg"}
}

func (c *ImageToPDFConverter) OutputType() string {
	return "application/pdf"
}

func (c *ImageToPDFConverter) Process(files []io.Reader, output io.Writer) error {
	if len(files) == 0 {
		return fmt.Errorf("no files provided")
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	
	for i, file := range files {
		// Read the image
		imgData, err := io.ReadAll(file)
		if err != nil {
			return fmt.Errorf("failed to read image %d: %w", i+1, err)
		}

		// Decode image to get dimensions
		img, format, err := image.DecodeConfig(bytes.NewReader(imgData))
		if err != nil {
			return fmt.Errorf("failed to decode image %d: %w", i+1, err)
		}

		// Add a new page
		pdf.AddPage()

		// Calculate dimensions to fit A4 page (210mm x 297mm)
		pageWidth := 210.0
		pageHeight := 297.0
		margin := 10.0

		// Calculate aspect ratio
		imgWidth := float64(img.Width)
		imgHeight := float64(img.Height)
		aspectRatio := imgWidth / imgHeight

		// Calculate fitted dimensions
		maxWidth := pageWidth - (2 * margin)
		maxHeight := pageHeight - (2 * margin)

		var finalWidth, finalHeight float64
		if aspectRatio > maxWidth/maxHeight {
			finalWidth = maxWidth
			finalHeight = maxWidth / aspectRatio
		} else {
			finalHeight = maxHeight
			finalWidth = maxHeight * aspectRatio
		}

		// Center the image
		x := (pageWidth - finalWidth) / 2
		y := (pageHeight - finalHeight) / 2

		// Register the image
		imageType := format
		if format == "jpeg" {
			imageType = "jpg"
		}
		
		// Create a unique name for each image
		imageName := fmt.Sprintf("img%d", i)
		pdf.RegisterImageOptionsReader(imageName, gofpdf.ImageOptions{ImageType: imageType}, bytes.NewReader(imgData))
		
		// Place the image
		pdf.ImageOptions(imageName, x, y, finalWidth, finalHeight, false, gofpdf.ImageOptions{ImageType: imageType}, 0, "")
	}

	// Write PDF to output
	err := pdf.Output(output)
	if err != nil {
		return fmt.Errorf("failed to generate PDF: %w", err)
	}

	return nil
}

// PDFMerger merges multiple PDF files into one
type PDFMerger struct{}

func (m *PDFMerger) Name() string {
	return "pdf-merger"
}

func (m *PDFMerger) Description() string {
	return "Merge multiple PDF files into a single PDF document"
}

func (m *PDFMerger) SupportedInputTypes() []string {
	return []string{"application/pdf"}
}

func (m *PDFMerger) OutputType() string {
	return "application/pdf"
}

func (m *PDFMerger) Process(files []io.Reader, output io.Writer) error {
	if len(files) == 0 {
		return fmt.Errorf("no files provided")
	}

	// Read all PDF files into memory
	var readers []io.ReadSeeker
	for i, file := range files {
		data, err := io.ReadAll(file)
		if err != nil {
			return fmt.Errorf("failed to read PDF %d: %w", i+1, err)
		}
		readers = append(readers, bytes.NewReader(data))
	}

	// Merge PDFs using pdfcpu - pass nil for default configuration
	err := api.MergeRaw(readers, output, false, nil)
	if err != nil {
		return fmt.Errorf("failed to merge PDFs: %w", err)
	}

	return nil
}
