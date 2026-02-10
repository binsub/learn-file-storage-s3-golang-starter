package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

const (
	maxUploadSize   = 50 * 1024 * 1024 // 50 MB
	maxMemory       = 32 * 1024 * 1024  // 32 MB
	maxFiles        = 20                // Maximum number of files to process
)

// handlerToolsList returns all available tools
func (cfg *apiConfig) handlerToolsList(w http.ResponseWriter, r *http.Request) {
	toolsList := cfg.toolRegistry.List()
	
	type toolResponse struct {
		Name                string   `json:"name"`
		Description         string   `json:"description"`
		SupportedInputTypes []string `json:"supportedInputTypes"`
		OutputType          string   `json:"outputType"`
	}

	response := make([]toolResponse, 0, len(toolsList))
	for _, tool := range toolsList {
		response = append(response, toolResponse{
			Name:                tool.Name(),
			Description:         tool.Description(),
			SupportedInputTypes: tool.SupportedInputTypes(),
			OutputType:          tool.OutputType(),
		})
	}

	respondWithJSON(w, http.StatusOK, response)
}

// handlerToolProcess handles file processing requests
func (cfg *apiConfig) handlerToolProcess(w http.ResponseWriter, r *http.Request) {
	toolName := r.PathValue("toolName")

	// Get the tool from registry
	tool, exists := cfg.toolRegistry.Get(toolName)
	if !exists {
		respondWithError(w, http.StatusNotFound, "Tool not found", nil)
		return
	}

	// Parse multipart form with size limit
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	err := r.ParseMultipartForm(maxMemory)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "File too large or invalid request", err)
		return
	}
	defer r.MultipartForm.RemoveAll()

	// Get uploaded files
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		respondWithError(w, http.StatusBadRequest, "No files provided", nil)
		return
	}

	if len(files) > maxFiles {
		respondWithError(w, http.StatusBadRequest, fmt.Sprintf("Too many files. Maximum is %d", maxFiles), nil)
		return
	}

	// Validate file types
	supportedTypes := make(map[string]bool)
	for _, t := range tool.SupportedInputTypes() {
		supportedTypes[t] = true
	}

	var fileReaders []io.Reader
	var openedFiles []*multipart.File

	// Open and validate each file
	for i, fileHeader := range files {
		// Validate MIME type
		contentType := fileHeader.Header.Get("Content-Type")
		if !supportedTypes[contentType] {
			respondWithError(w, http.StatusBadRequest, 
				fmt.Sprintf("File %d has unsupported type: %s. Supported types: %v", 
					i+1, contentType, tool.SupportedInputTypes()), nil)
			// Close any opened files
			for _, f := range openedFiles {
				(*f).Close()
			}
			return
		}

		// Open the file
		file, err := fileHeader.Open()
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, 
				fmt.Sprintf("Failed to open file %d", i+1), err)
			// Close any opened files
			for _, f := range openedFiles {
				(*f).Close()
			}
			return
		}

		openedFiles = append(openedFiles, &file)
		fileReaders = append(fileReaders, file)
	}

	// Close files when done
	defer func() {
		for _, f := range openedFiles {
			(*f).Close()
		}
	}()

	// Process files
	var output bytes.Buffer
	err = tool.Process(fileReaders, &output)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to process files", err)
		return
	}

	// Set response headers
	w.Header().Set("Content-Type", tool.OutputType())
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"output.pdf\""))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", output.Len()))

	// Write the output
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(output.Bytes())
	if err != nil {
		// Log error but can't respond with error at this point
		fmt.Printf("Failed to write response: %v\n", err)
	}
}
