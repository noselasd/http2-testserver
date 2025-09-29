package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func handleAllPaths(w http.ResponseWriter, r *http.Request) {
	// Generate a unique filename based on timestamp and path
	timestamp := time.Now().Format("20060102_150405_000")
	safePath := strings.ReplaceAll(r.URL.Path, "/", "_")
	if safePath == "" || safePath == "_" {
		safePath = "root"
	}
	filename := fmt.Sprintf("requests/%s_%s_%s.txt", timestamp, r.Method, safePath)

	// Create the file
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Failed to create file %s: %v", filename, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Write request metadata to file
	metadata := fmt.Sprintf("Method: %s\nPath: %s\nRemote Addr: %s\nUser-Agent: %s\nContent-Length: %d\nHeaders:\n",
		r.Method, r.URL.Path, r.RemoteAddr, r.UserAgent(), r.ContentLength)

	for name, values := range r.Header {
		for _, value := range values {
			metadata += fmt.Sprintf("  %s: %s\n", name, value)
		}
	}
	metadata += "\nBody:\n"

	if _, err := file.WriteString(metadata); err != nil {
		log.Printf("Failed to write metadata to file %s: %v", filename, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Stream the request body to the file
	bytesWritten, err := io.Copy(file, r.Body)
	if err != nil {
		log.Printf("Failed to stream body to file %s: %v", filename, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	log.Printf("Handled %s %s - wrote %d bytes to %s", r.Method, r.URL.Path, bytesWritten, filename)

}

func generateSelfSignedCert() error {
	// Check if certificate files already exist
	if _, err := os.Stat("server.crt"); err == nil {
		if _, err := os.Stat("server.key"); err == nil {
			log.Println("Certificate files already exist, skipping generation")
			return nil
		}
	}

	log.Println("Generating self-signed certificate...")

	// Check if openssl is available
	if _, err := exec.LookPath("openssl"); err != nil {
		return fmt.Errorf("openssl not found - please install openssl or provide server.crt and server.key files")
	}

	// Use openssl to generate self-signed certificate
	cmd := exec.Command("openssl", "req", "-x509", "-newkey", "rsa:4096", "-keyout", "server.key", "-out", "server.crt", "-days", "365", "-nodes", "-subj", "/C=US/ST=State/L=City/O=Organization/CN=localhost")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to generate certificate: %v", err)
	}

	log.Println("Self-signed certificate generated successfully")
	return nil
}

func main() {
	// Command line flags
	useTLS := flag.Bool("tls", false, "Enable TLS/HTTPS mode. Self signed certificate is generated unless server.crt and server.key file exists already")
	port := flag.String("port", "8080", "Port to listen on")
	flag.Parse()

	// Create a directory for storing request bodies if it doesn't exist
	if err := os.MkdirAll("requests", 0755); err != nil {
		log.Fatal("Failed to create requests directory:", err)
	}

	// Create a handler that handles all paths
	handler := http.HandlerFunc(handleAllPaths)

	addr := ":" + *port
	server := &http.Server{
		Addr: addr,
	}

	if *useTLS {
		// Configure TLS for HTTP/2
		tlsConfig := &tls.Config{
			NextProtos: []string{"h2", "http/1.1"},
		}
		server.TLSConfig = tlsConfig
		server.Handler = handler

		// Enable HTTP/2 for TLS
		if err := http2.ConfigureServer(server, &http2.Server{}); err != nil {
			log.Fatal("Failed to configure HTTP/2:", err)
		}

		// Generate self-signed certificate for testing
		if err := generateSelfSignedCert(); err != nil {
			log.Fatal("Failed to generate certificate:", err)
		}

		log.Printf("Starting HTTPS/HTTP2 server on %s", addr)
		log.Fatal(server.ListenAndServeTLS("server.crt", "server.key"))
	} else {
		// Configure h2c (HTTP/2 cleartext) support
		// This enables both h2c upgrade and h2c prior knowledge
		h2cHandler := h2c.NewHandler(handler, &http2.Server{})
		server.Handler = h2cHandler

		log.Printf("Starting HTTP server with h2c support on %s", addr)
		log.Fatal(server.ListenAndServe())
	}
}
