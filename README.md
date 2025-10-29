# OUIja

A Go library for identifying device manufacturers from MAC addresses using the official OUI database maintained by Wireshark.

## Features

- **Fast lookup**: In-memory search with single load using sync.Once
- **Parallel lookup**: Functions to process multiple MACs simultaneously using goroutines
- **Reverse lookup**: Find OUIs by manufacturer name
- **Pattern search**: Search manufacturers by substring
- **Top vendors**: List manufacturers with the most registered OUIs
- **Integrated benchmarking**: Test lookup operation performance
- **Flexible formats**: Accepts MAC addresses with `:`, `-`, `.`, spaces, or no separators
- **Smart caching**: Automatic download and local caching of OUI database
- **Automatic updates**: Configurable TTL to keep data current
- **Robust fallback**: Uses local file if download fails
- **Stdlib only**: No external dependencies

## Installation

```bash
go get github.com/lucasrafaldini/ouija
```

## Basic Usage

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/lucasrafaldini/ouija"
)

func main() {
    // Look up the manufacturer of a MAC address
    vendor, err := ouija.GetVendor("00:50:56:12:34:56")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Vendor: %s\n", vendor) // Output: Vendor: VMware
}
```

## Advanced Lookup Features

### Parallel Lookup of Multiple MACs

```go
package main

import (
    "fmt"
    "github.com/lucasrafaldini/ouija"
)

func main() {
    macs := []string{
        "00:50:56:12:34:56", // VMware
        "A4:5E:60:12:34:56", // Apple
        "00:00:0C:12:34:56", // Cisco
    }
    
    // Parallel lookup of multiple MACs
    results := ouija.LookupVendors(macs)
    
    for _, result := range results {
        if result.Error != nil {
            fmt.Printf("%s → Error: %v\n", result.MAC, result.Error)
        } else {
            fmt.Printf("%s → %s\n", result.MAC, result.Vendor)
        }
    }
}
```

### Detailed Lookup with Additional Information

```go
// Get detailed information about a MAC address
result, err := ouija.LookupVendor("00:50:56:12:34:56")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("MAC: %s\n", result.MAC)
fmt.Printf("Vendor: %s\n", result.Vendor)
fmt.Printf("OUI: %s\n", result.OUI)
```

### Reverse Lookup: Manufacturer → MACs

```go
// Find OUIs for a specific manufacturer
macs, err := ouija.GetMACsForVendor("Apple")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Apple has %d registered OUIs:\n", len(macs))
for i, mac := range macs {
    if i >= 5 { // Show only first 5
        fmt.Printf("... and %d more\n", len(macs)-5)
        break
    }
    fmt.Printf("  %s\n", mac)
}
```

### Pattern Search

```go
// Search for manufacturers containing "apple" in name
vendors := ouija.SearchVendors("apple")
fmt.Printf("Found %d manufacturers:\n", len(vendors))

for _, vendor := range vendors {
    fmt.Printf("- %s (%d OUIs)\n", vendor.Vendor, vendor.Count)
}
```

### Top Manufacturers

```go
// List the top 10 manufacturers by number of OUIs
topVendors := ouija.GetTopVendors(10)
fmt.Println("Top 10 manufacturers by number of OUIs:")

for i, vendor := range topVendors {
    fmt.Printf("%d. %s (%d OUIs)\n", i+1, vendor.Vendor, vendor.Count)
}
```

### Performance Benchmarking

```go
// Test operation performance
testMACs := []string{
    "00:50:56:12:34:56",
    "A4:5E:60:12:34:56", 
    "00:00:0C:12:34:56",
}

result := ouija.BenchmarkLookup(testMACs, 1000)
fmt.Printf("Benchmark Results:\n")
fmt.Printf("  Sequential: %.2f µs (%.2f QPS)\n", 
    float64(result.SequentialTime.Nanoseconds())/1000, result.SequentialQPS)
fmt.Printf("  Parallel: %.2f µs (%.2f QPS)\n", 
    float64(result.ParallelTime.Nanoseconds())/1000, result.ParallelQPS)
fmt.Printf("  Speedup: %.2fx\n", result.Speedup)
```

### Lookup with Timeout and Context

```go
import (
    "context"
    "time"
)

// Lookup with timeout
results := ouija.LookupVendorsWithTimeout(macs, 5*time.Second)

// Lookup with cancellable context
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

results := ouija.LookupVendorsWithContext(ctx, macs)
```

## Supported MAC Formats

The library accepts various MAC address formats:

```go
// All these formats are valid:
ouija.GetVendor("00:50:56:12:34:56")  // With colons
ouija.GetVendor("00-50-56-12-34-56")  // With dashes
ouija.GetVendor("005056123456")       // Without separators
ouija.GetVendor("00 50 56 12 34 56")  // With spaces
ouija.GetVendor("00.50.56.12.34.56")  // With dots
```

## Advanced API

### Custom Configuration

```go
package main

import (
    "github.com/lucasrafaldini/ouija"
    "path/filepath"
    "os"
    "time"
)

func main() {
    // Custom configuration
    homeDir, _ := os.UserHomeDir()
    config := &ouija.FetcherConfig{
        CacheDir:  filepath.Join(homeDir, ".config", "ouija"),
        CacheFile: "manuf",
        URL:       "https://www.wireshark.org/download/automated/data/manuf",
        TTL:       24 * time.Hour, // Update every 24h
    }
    
    // Create custom instance
    vl := ouija.NewVendorLookup(config)
    
    // Load database
    if err := vl.LoadDatabase(); err != nil {
        log.Fatal(err)
    }
    
    // Use custom instance
    vendor, err := vl.GetVendor("A4:5E:60:12:34:56")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Vendor: %s\n", vendor) // Output: Vendor: Apple
}
```

### Database Information

```go
// Get database size
size, err := ouija.GetDatabaseInfo()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Database has %d OUI entries\n", size)

// Force database update
err = ouija.ReloadDatabase()
if err != nil {
    log.Fatal(err)
}
```

## Project Structure

```
ouija/
├── go.mod
├── go.sum
├── cmd/
│   └── ouija/
│       └── main.go          // CLI tool
├── examples/
│   └── lookup_demo.go       // usage examples  
├── fetcher.go               // file download and caching
├── lookup.go                // unified parallel lookup API
├── lookup_test.go           // automated tests
├── parser.go                // manuf file parsing
├── utils.go                 // MAC normalization
├── vendor_lookup.go         // core lookup logic
└── testdata/
    └── manuf_sample         // test data
```

## Command Line Tool

OUIja includes a full-featured CLI tool for MAC address lookups and vendor analysis:

### Installation & Usage

```bash
# Clone and build
git clone https://github.com/lucasrafaldini/ouija.git
cd ouija
go build -o ouija ./cmd/ouija

# Basic MAC lookup
./ouija 00:50:56:12:34:56

# Batch lookup of multiple MACs
./ouija --batch "00:50:56:12:34:56,A4:5E:60:12:34:56"

# Find all MACs for a vendor
./ouija --vendor Apple

# Search vendors by pattern
./ouija --search apple

# Show top vendors by OUI count
./ouija --top 10

# Database information
./ouija --info

# Performance benchmarking
./ouija --benchmark

# JSON output format
./ouija --json 00:50:56:12:34:56

# Help and version
./ouija --help
./ouija --version
```

### CLI Features

- **Single & batch lookups**: Process one or multiple MAC addresses
- **Vendor search**: Find MAC prefixes by manufacturer name
- **Pattern matching**: Search vendors using substring patterns
- **Top vendors**: List manufacturers with most OUI registrations
- **Database stats**: View OUI database information and status
- **Performance testing**: Built-in benchmarking capabilities
- **Multiple output formats**: Plain text and JSON output
- **Flexible input**: Accepts various MAC address formats
- **Timeout control**: Configurable operation timeouts

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific tests
go test -run TestLookupVendor
```

## Cache and Performance

### Cache Location

By default, the `manuf` file is stored in:
- Linux/macOS: `~/.cache/ouija/manuf`
- Windows: `%USERPROFILE%\.cache\ouija\manuf`

### TTL (Time To Live)

The file is considered valid for 7 days by default. After this period:
1. The library will try to download an updated version
2. If download fails, uses cached version
3. If no cache exists, returns error

### Performance

- **First access**: ~100-500ms (file download)
- **Subsequent accesses**: ~1-5ms (in-memory lookup)
- **Memory usage**: ~2-5MB (depending on OUI database size)

## Error Handling

The library handles various error types:

```go
vendor, err := ouija.GetVendor("invalid-mac")
if err != nil {
    switch {
    case strings.Contains(err.Error(), "invalid MAC address"):
        fmt.Println("Invalid MAC format")
    case strings.Contains(err.Error(), "vendor not found"):
        fmt.Println("OUI not found in database")
    case strings.Contains(err.Error(), "failed to"):
        fmt.Println("Network or file error")
    default:
        fmt.Printf("Unknown error: %v\n", err)
    }
}
```

## API Reference

### Core Functions

- `GetVendor(mac string) (string, error)` - Simple vendor lookup
- `LookupVendor(mac string) (*LookupResult, error)` - Detailed lookup with additional info
- `LookupVendors(macs []string) []*LookupResult` - Parallel lookup of multiple MACs
- `LookupVendorsWithTimeout(macs []string, timeout time.Duration)` - Lookup with timeout
- `LookupVendorsWithContext(ctx context.Context, macs []string)` - Lookup with context

### Reverse Lookup Functions

- `FindVendor(vendorName string) (*VendorInfo, error)` - Find vendor by exact name
- `FindVendors(vendorNames []string) []*VendorInfo` - Find multiple vendors
- `GetMACsForVendor(vendorName string) ([]string, error)` - Get all MACs for a vendor
- `SearchVendors(pattern string) []*VendorInfo` - Search vendors by pattern
- `GetTopVendors(limit int) []*VendorInfo` - Get top vendors by OUI count

### Utility Functions

- `GetDatabaseInfo() (int, error)` - Get database size information
- `ReloadDatabase() error` - Force database reload
- `BenchmarkLookup(macs []string, iterations int) *BenchmarkResult` - Performance benchmarking

## Requirements

- Go 1.21 or higher
- Internet connection (only for first run or updates)

## Contributing

1. Fork the project
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Credits

- **Wireshark Foundation**: For maintaining the official OUI database
- **IEEE**: For standardizing the OUI system

## Useful Resources

- [IEEE OUI Registry](https://regauth.standards.ieee.org/standards-ra-web/pub/view.html#registries)
- [Wireshark OUI Database](https://www.wireshark.org/download/automated/data/manuf)
- [MAC Address Format Specification](https://standards.ieee.org/wp-content/uploads/import/documents/tutorials/eui.pdf)