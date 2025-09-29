# HTTP/2 Test Server

A simple HTTP/2 test server written in Go that captures and logs all incoming requests to files.

## Features

- **HTTP/2 Support**: Works with both TLS (h2) and cleartext (h2c) modes
- **Request Logging**: All requests are saved to individual files with timestamps
- **Streaming**: Efficiently streams request bodies directly to disk without buffering in memory
- **Self-signed Certificates**: Automatically generates certificates for HTTPS mode
- **All Paths**: Handles requests to any path

## Installation

```bash
go mod tidy
go build
```

## Usage

### HTTP Mode (with h2c support)
```bash
./nokia-http2-testserver
```
Server runs on `http://localhost:8080`

### HTTPS Mode (with HTTP/2)
```bash
./nokia-http2-testserver -tls
```
Server runs on `https://localhost:8080`

### Custom Port
```bash
./nokia-http2-testserver -port 9090
```

## Testing with curl

### Basic GET request
```bash
curl --http2-prior-knowledge http://localhost:8080/test
```

### POST with JSON data
```bash
curl --http2-prior-knowledge -X POST -H "Content-Type: application/json" -d '{"key":"value"}' http://localhost:8080/api
```

### POST binary data from file
```bash
curl --http2-prior-knowledge -X POST --data-binary @filename.bin -H "Content-Type: application/octet-stream" http://localhost:8080/upload
```

### HTTPS requests (skip certificate verification for self-signed cert)
```bash
curl -k --http2 https://localhost:8080/test
```

## Request Storage

All requests are stored in the `requests/` directory with filenames in the format:
```
YYYYMMDD_HHMMSS_000_METHOD_path.txt
```

Each file contains:
- Request metadata (method, path, headers, etc.)
- Complete request body

## Notes

- The server uses streaming I/O, so it can handle large file uploads without consuming excessive memory
- Self-signed certificates are automatically generated for HTTPS mode
- All request paths are accepted and logged
