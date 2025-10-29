package ouija

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	// Official Wireshark manuf file URL
	DefaultManufURL = "https://www.wireshark.org/download/automated/data/manuf"

	// Default cache path
	DefaultCacheDir  = ".cache/ouija"
	DefaultCacheFile = "manuf"

	// Default TTL for the file (7 days)
	DefaultTTL = 7 * 24 * time.Hour
)

// FetcherConfig contains configurations for the fetcher
type FetcherConfig struct {
	CacheDir  string
	CacheFile string
	URL       string
	TTL       time.Duration
	Quiet     bool
}

// NewDefaultFetcherConfig returns a default configuration
func NewDefaultFetcherConfig() *FetcherConfig {
	homeDir, _ := os.UserHomeDir()
	return &FetcherConfig{
		CacheDir:  filepath.Join(homeDir, DefaultCacheDir),
		CacheFile: DefaultCacheFile,
		URL:       DefaultManufURL,
		TTL:       DefaultTTL,
		Quiet:     false,
	}
}

// Fetcher is responsible for managing the manuf file
type Fetcher struct {
	config *FetcherConfig
}

// NewFetcher creates a new fetcher with the provided configuration
func NewFetcher(config *FetcherConfig) *Fetcher {
	if config == nil {
		config = NewDefaultFetcherConfig()
	}
	return &Fetcher{config: config}
}

// GetManufFile returns the path to the manuf file, downloading if necessary
func (f *Fetcher) GetManufFile() (string, error) {
	filePath := filepath.Join(f.config.CacheDir, f.config.CacheFile)

	// Check if file needs to be downloaded
	if f.shouldDownload(filePath) {
		if err := f.downloadManufFile(filePath); err != nil {
			// If download fails, try to use existing local file
			if f.fileExists(filePath) {
				if !f.config.Quiet {
					fmt.Printf("Warning: failed to download manuf file, using cached version: %v\n", err)
				}
				return filePath, nil
			}
			return "", fmt.Errorf("failed to download manuf file and no cached version available: %w", err)
		}
	} else {
		// Using cached file
		if !f.config.Quiet {
			fmt.Printf("Using cached manuf file: %s\n", filePath)
		}
	}

	return filePath, nil
}

// shouldDownload checks if the file should be downloaded (doesn't exist or is expired)
func (f *Fetcher) shouldDownload(filePath string) bool {
	if !f.fileExists(filePath) {
		return true
	}

	// Check if file is expired
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return true
	}

	return time.Since(fileInfo.ModTime()) > f.config.TTL
}

// fileExists checks if the file exists
func (f *Fetcher) fileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return err == nil
}

// downloadManufFile downloads the manuf file from the configured URL
func (f *Fetcher) downloadManufFile(filePath string) error {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(f.config.CacheDir, 0755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	// Download the file
	resp, err := http.Get(f.config.URL)
	if err != nil {
		return fmt.Errorf("failed to download from %s: %w", f.config.URL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// Create temporary file
	tmpFile := filePath + ".tmp"
	file, err := os.Create(tmpFile)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer file.Close()

	// Copy content
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		os.Remove(tmpFile)
		return fmt.Errorf("failed to write file: %w", err)
	}

	// Move temporary file to final location
	if err := os.Rename(tmpFile, filePath); err != nil {
		os.Remove(tmpFile)
		return fmt.Errorf("failed to move temp file: %w", err)
	}

	if !f.config.Quiet {
		fmt.Printf("Downloaded manuf file to: %s\n", filePath)
	}
	return nil
}

// ForceUpdate forces download of a new version of the file
func (f *Fetcher) ForceUpdate() error {
	filePath := filepath.Join(f.config.CacheDir, f.config.CacheFile)
	return f.downloadManufFile(filePath)
}
