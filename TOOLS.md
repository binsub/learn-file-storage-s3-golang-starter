# Tiny Tools - PDF Converter Documentation

## Overview

This application now includes an extensible tool system for performing various file operations. The architecture is designed to be maintainable, extensible, and easy to upgrade with new tools.

## Architecture

### Tool Framework

The tool system is built around a plugin-style architecture:

- **Tool Interface**: Each tool implements the `Tool` interface defined in `internal/tools/tool.go`
- **Tool Registry**: A central registry manages all available tools and provides a clean way to add new tools
- **API Layer**: RESTful API endpoints handle tool discovery and file processing
- **Frontend**: Clean, user-friendly interface for selecting and using tools

### Adding New Tools

To add a new tool:

1. Create a new type that implements the `Tool` interface:
   ```go
   type MyNewTool struct{}
   
   func (t *MyNewTool) Name() string { return "my-new-tool" }
   func (t *MyNewTool) Description() string { return "Description of what it does" }
   func (t *MyNewTool) SupportedInputTypes() []string { return []string{"mime/type"} }
   func (t *MyNewTool) OutputType() string { return "output/mime-type" }
   func (t *MyNewTool) Process(files []io.Reader, output io.Writer) error {
       // Implementation here
       return nil
   }
   ```

2. Register the tool in `main.go`:
   ```go
   toolRegistry.Register(&MyNewTool{})
   ```

3. The tool will automatically appear in the UI and be available via the API

## Available Tools

### 1. Image to PDF Converter

**Name**: `image-to-pdf`

**Description**: Converts multiple images (JPEG, PNG) into a single PDF document

**Input**: JPEG, PNG image files

**Output**: PDF document

**Features**:
- Supports multiple images in a single conversion
- Automatically scales images to fit A4 page size
- Maintains aspect ratio
- Centers images on each page

### 2. PDF Merger

**Name**: `pdf-merger`

**Description**: Merges multiple PDF files into a single PDF document

**Input**: PDF files

**Output**: Single merged PDF document

**Features**:
- Preserves original PDF formatting
- Maintains page order based on upload order
- Handles various PDF versions

## API Endpoints

### List Available Tools

**GET** `/api/tools`

Returns a list of all available tools with their capabilities.

**Response**:
```json
[
  {
    "name": "image-to-pdf",
    "description": "Convert multiple images (JPEG, PNG) into a single PDF document",
    "supportedInputTypes": ["image/jpeg", "image/png", "image/jpg"],
    "outputType": "application/pdf"
  }
]
```

### Process Files

**POST** `/api/tools/{toolName}/process`

Process files using the specified tool.

**Request**: `multipart/form-data` with files field containing one or more files

**Response**: The processed output file (e.g., PDF)

**Example**:
```bash
curl -X POST \
  -F "files=@image1.jpg" \
  -F "files=@image2.jpg" \
  http://localhost:8091/api/tools/image-to-pdf/process \
  -o output.pdf
```

## Security Features

- **File Size Limits**: Maximum upload size of 50 MB
- **File Count Limits**: Maximum of 20 files per request
- **MIME Type Validation**: Only accepts files matching the tool's supported types
- **Input Validation**: All inputs are validated before processing
- **No Authentication Required**: Tools are publicly accessible (can be changed by adding auth middleware)

## Technologies Used

### Backend
- **Go 1.24**: Modern, performant language
- **gofpdf**: Popular library for PDF creation (1.5k+ stars, actively maintained)
- **pdfcpu**: Popular library for PDF manipulation (6k+ stars, actively maintained)
- **Standard Library**: Leverages Go's robust standard library

### Frontend
- **Vanilla JavaScript**: No framework dependencies, lightweight
- **Modern HTML5**: Semantic markup
- **CSS3**: Clean, responsive design

## Usage

### Web Interface

1. Navigate to `http://localhost:8091/app/tools.html`
2. Click on a tool card to select it
3. Choose files using the file picker
4. Click "Process Files" to convert
5. The output will automatically download

### Programmatic Usage

```bash
# Convert images to PDF
curl -X POST \
  -F "files=@photo1.jpg" \
  -F "files=@photo2.jpg" \
  http://localhost:8091/api/tools/image-to-pdf/process \
  -o result.pdf

# Merge PDFs
curl -X POST \
  -F "files=@document1.pdf" \
  -F "files=@document2.pdf" \
  http://localhost:8091/api/tools/pdf-merger/process \
  -o merged.pdf
```

## Future Enhancements

The extensible architecture makes it easy to add:
- PDF to Image converter
- Image compression/optimization
- Document format conversion (Word, Excel to PDF)
- Watermarking tools
- PDF splitting
- OCR (Optical Character Recognition)
- And many more...

## Maintenance

### Dependencies

All dependencies are tracked in `go.mod` and can be updated with:
```bash
go get -u ./...
go mod tidy
```

### Security Updates

Check for security vulnerabilities in dependencies:
```bash
go list -json -m all | nancy sleuth
```

Or use GitHub's dependency scanning.

## License

Same as the main project.
