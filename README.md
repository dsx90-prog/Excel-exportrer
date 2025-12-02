# Excel Exporter

A high-performance Excel file generator and exporter built with Go, designed to handle large datasets efficiently with support for concurrent processing.

> **Note:** For Russian documentation, see [README_RU.md](README_RU.md)

## Key Features

- 🌐 **API-First Design**: Built specifically for fetching and processing data from REST APIs
- 🔄 **Automatic Pagination**: Handles API pagination automatically to fetch all available data
- 🔐 **Authentication Support**: Works with various authentication methods (Bearer tokens, OAuth, etc.)
- 🚀 **High Performance**: Concurrent processing for handling large datasets efficiently
- 📊 **Data Transformation**: Map complex API responses to clean Excel formats
- 🔄 **API Integration**: Fetch data from external APIs with authentication and pagination support
- 🎨 **Custom Styling**: Full control over cell styles, fonts, colors, and borders
- 🔗 **Nested Data Support**: Access nested object properties using dot notation (e.g., `merchant.title`)
- 📑 **Multiple Sheets**: Create Excel files with multiple sheets in a single request
- 💾 **Multiple Storage Options**: Save files locally or to Google Drive
- 🛠 **Easy Integration**: Simple REST API for easy integration with other services
- 🧪 **Well-Tested**: Comprehensive test coverage for reliable operation
- 📦 **Modular Design**: Clean architecture with separate layers for handlers, services, and repositories

## Getting Started with API Data Export

### Prerequisites for API Integration

1. **API Access**
   - Valid API endpoint URL
   - Authentication method (Bearer token, OAuth, etc.)
   - Required headers or parameters

2. **Response Structure**
   - Understand the JSON structure of your API responses
   - Identify pagination parameters if applicable
   - Note any nested data structures that need flattening

3. **Data Mapping**
   - Map API fields to Excel columns
   - Define data types and formatting
   - Set up any required data transformations

## Quick Start Guide

### Prerequisites

- Go 1.24 or higher
- Google Cloud Platform account (for Google Drive integration, optional)

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/excelExporter.git
   cd excelExporter
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Configure environment variables (create a `.env` file):
   ```
   GOOGLE_CREDENTIALS=path/to/your/credentials.json
   PORT=8090
   ```

### Running the Application

```bash
go run main.go
```

The server will start on `http://localhost:8090` by default.

## API Endpoints

### Generate Excel File with API Data

Example request to generate an Excel file with data loaded from an external API:

```http
POST /generate-excel
Content-Type: application/json

{
  "structure": [
    {
      "name": "Products",
      "table": {
        "A1": {
          "apiConfig": {
            "method": "POST",
            "url": "https://api.your-service.com/products",
            "token": "your-access-token",
            "responseStructMap": {
              "data": "items",
              "page": "currentPage",
              "totalPages": "totalPages"
            }
          },
          "fieldMap": [
            {
              "attribute": "id",
              "title": "ID",
              "titleStyle": {
                "font": {"bold": true, "color": "FFFFFF"},
                "bgColor": "2C3E50"
              }
            },
            {
              "attribute": "name",
              "title": "Product Name",
              "valueStyle": {
                "font": {"bold": true, "color": "2980B9"}
              }
            },
            {
              "attribute": "price",
              "title": "Price",
              "valueStyle": {
                "numFmt": "$#,##0.00"
              }
            },
            {
              "attribute": "stock.quantity",
              "title": "In Stock",
              "valueStyle": {
                "conditionalFormatting": {
                  "type": "cellIs",
                  "criteria": "lessThan",
                  "value": 10,
                  "style": {"bgColor": "F5B041", "font": {"color": "FFFFFF"}}
                }
              }
            }
          ]
        }
      }
    }
  ],
  "save": {
    "local": true,
    "googleDrive": {
      "folderId": "your-folder-id"
    }
  }
}
```

### Request Parameters:

1. **apiConfig**: API access configuration
   - `method`: HTTP method (GET, POST, etc.)
   - `url`: API endpoint URL
   - `token`: Authorization token
   - `responseStructMap`: Mapping of API response fields

2. **fieldMap**: Field mapping configuration
   - `attribute`: Path to the field in API response (supports dot notation for nested objects)
   - `title`: Column header in Excel
   - `valueStyle`: Styling for cell values
   - `titleStyle`: Styling for column headers

3. **save**: Save options
   - `local`: Save locally
   - `googleDrive`: Google Drive settings

### API Response:

```json
{
  "success": true,
  "filePath": "/path/to/generated/file.xlsx",
  "googleDriveUrl": "https://drive.google.com/..."
}
```

### Health Check

```http
GET /health
```

## Configuration

The application can be configured using environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Port to run the server on | `8090` |
| `GOOGLE_CREDENTIALS` | Path to Google Cloud credentials file | - |

## Architecture

```
.
├── handler/         # HTTP request handlers
├── model/           # Data models and DTOs
├── pkg/             # External service integrations
│   ├── google/      # Google Drive integration
│   ├── local/       # Local file system storage
│   └── yandex/      # Yandex.Disk integration (planned)
├── service/         # Business logic
│   ├── api/         # API client implementations
│   └── excel/       # Excel generation logic
└── validators/      # Custom validators
```

## Performance

The application is optimized for performance with:
- Concurrent sheet processing
- Memory-efficient streaming for large files
- Configurable worker pool for parallel processing
- Batch API requests with automatic pagination handling
- Efficient memory management for large datasets

## Contributing

1. Fork the repository
2. Create a new feature branch
3. Commit your changes
4. Push to the branch
5. Create a new Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
