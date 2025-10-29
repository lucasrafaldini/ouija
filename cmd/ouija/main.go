package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lucasrafaldini/ouija"
)

const (
	version = "1.0.0"
	usage   = `OUIja - MAC Address Vendor Lookup Tool

USAGE:
    ouija [FLAGS] <MAC_ADDRESS>
    ouija [FLAGS] --batch <MAC1,MAC2,MAC3>
    ouija [FLAGS] --vendor <VENDOR_NAME>
    ouija [FLAGS] --search <PATTERN>

EXAMPLES:
    ouija 00:50:56:12:34:56                    # Look up single MAC
    ouija --batch "00:50:56:12:34:56,A4:5E:60:12:34:56"  # Look up multiple MACs
    ouija --vendor Apple                       # Find MACs for vendor
    ouija --search apple                       # Search vendors by pattern
    ouija --top 10                            # Show top 10 vendors
    ouija --info                              # Show database info
    ouija --benchmark                         # Run performance benchmark

FLAGS:`
)

type Config struct {
	showVersion   bool
	showHelp      bool
	showInfo      bool
	runBenchmark  bool
	batchLookup   string
	vendorLookup  string
	searchPattern string
	topVendors    int
	outputJSON    bool
	quiet         bool
	timeout       time.Duration
}

func main() {
	config := parseFlags()

	// Set global quiet mode based on CLI flag
	ouija.SetQuietMode(config.quiet)

	if config.showHelp {
		printUsage()
		return
	}

	if config.showVersion {
		fmt.Printf("OUIja version %s\n", version)
		return
	}

	if config.showInfo {
		showDatabaseInfo(config)
		return
	}

	if config.runBenchmark {
		runBenchmark(config)
		return
	}

	if config.topVendors > 0 {
		showTopVendors(config)
		return
	}

	if config.searchPattern != "" {
		searchVendors(config)
		return
	}

	if config.vendorLookup != "" {
		vendorToMACs(config)
		return
	}

	if config.batchLookup != "" {
		batchLookup(config)
		return
	}

	// Single MAC lookup
	if len(os.Args) < 2 || (len(flag.Args()) == 0) {
		printUsage()
		os.Exit(1)
	}

	mac := flag.Args()[0]
	lookupSingleMAC(config, mac)
}

func parseFlags() *Config {
	config := &Config{}

	flag.BoolVar(&config.showVersion, "version", false, "Show version information")
	flag.BoolVar(&config.showVersion, "v", false, "Show version information (short)")
	flag.BoolVar(&config.showHelp, "help", false, "Show help information")
	flag.BoolVar(&config.showHelp, "h", false, "Show help information (short)")
	flag.BoolVar(&config.showInfo, "info", false, "Show database information")
	flag.BoolVar(&config.runBenchmark, "benchmark", false, "Run performance benchmark")
	flag.StringVar(&config.batchLookup, "batch", "", "Lookup multiple MACs (comma-separated)")
	flag.StringVar(&config.vendorLookup, "vendor", "", "Find MAC prefixes for vendor")
	flag.StringVar(&config.searchPattern, "search", "", "Search vendors by pattern")
	flag.IntVar(&config.topVendors, "top", 0, "Show top N vendors by OUI count")
	flag.BoolVar(&config.outputJSON, "json", false, "Output results in JSON format")
	flag.BoolVar(&config.quiet, "quiet", false, "Suppress informational output")
	flag.BoolVar(&config.quiet, "q", false, "Suppress informational output (short)")
	flag.DurationVar(&config.timeout, "timeout", 30*time.Second, "Timeout for operations")

	flag.Usage = printUsage
	flag.Parse()

	return config
}

func printUsage() {
	fmt.Println(usage)
	flag.PrintDefaults()
	fmt.Printf("\nFor more information, visit: https://github.com/lucasrafaldini/ouija\n")
}

func lookupSingleMAC(config *Config, mac string) {
	if !config.quiet {
		fmt.Printf("Looking up MAC: %s\n", mac)
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.timeout)
	defer cancel()

	results := ouija.LookupVendorsWithContext(ctx, []string{mac})
	if len(results) == 0 {
		fmt.Fprintf(os.Stderr, "Error: No results returned\n")
		os.Exit(1)
	}

	result := results[0]
	if result.Error != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", result.Error)
		os.Exit(1)
	}

	if config.outputJSON {
		output, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(output))
	} else {
		fmt.Printf("Vendor: %s\n", result.Vendor)
		if !config.quiet {
			fmt.Printf("MAC: %s\n", result.MAC)
		}
	}
}

func batchLookup(config *Config) {
	macs := strings.Split(config.batchLookup, ",")
	for i, mac := range macs {
		macs[i] = strings.TrimSpace(mac)
	}

	if !config.quiet {
		fmt.Printf("Looking up %d MAC addresses...\n", len(macs))
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.timeout)
	defer cancel()

	results := ouija.LookupVendorsWithContext(ctx, macs)

	if config.outputJSON {
		output, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(output))
	} else {
		for _, result := range results {
			if result.Error != nil {
				fmt.Printf("%-18s → Error: %v\n", result.MAC, result.Error)
			} else {
				fmt.Printf("%-18s → %s\n", result.MAC, result.Vendor)
			}
		}
	}
}

func vendorToMACs(config *Config) {
	if !config.quiet {
		fmt.Printf("Finding MAC prefixes for vendor: %s\n", config.vendorLookup)
	}

	macs, err := ouija.GetMACsForVendor(config.vendorLookup)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if config.outputJSON {
		result := map[string]interface{}{
			"vendor": config.vendorLookup,
			"count":  len(macs),
			"macs":   macs,
		}
		output, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(output))
	} else {
		fmt.Printf("Found %d MAC prefixes for %s:\n", len(macs), config.vendorLookup)
		for i, mac := range macs {
			if i >= 20 && !config.quiet { // Limit output unless quiet mode
				fmt.Printf("... and %d more (use --json for full list)\n", len(macs)-20)
				break
			}
			fmt.Printf("  %s\n", mac)
		}
	}
}

func searchVendors(config *Config) {
	if !config.quiet {
		fmt.Printf("Searching for vendors matching: %s\n", config.searchPattern)
	}

	vendors := ouija.SearchVendors(config.searchPattern)

	if config.outputJSON {
		output, _ := json.MarshalIndent(vendors, "", "  ")
		fmt.Println(string(output))
	} else {
		if len(vendors) == 0 {
			fmt.Printf("No vendors found matching '%s'\n", config.searchPattern)
			return
		}

		fmt.Printf("Found %d vendors:\n", len(vendors))
		for i, vendor := range vendors {
			if i >= 10 && !config.quiet { // Limit output unless quiet mode
				fmt.Printf("... and %d more (use --json for full list)\n", len(vendors)-10)
				break
			}
			fmt.Printf("  %-20s (%d OUIs)\n", vendor.Vendor, vendor.Count)
		}
	}
}

func showTopVendors(config *Config) {
	if !config.quiet {
		fmt.Printf("Top %d vendors by OUI count:\n", config.topVendors)
	}

	vendors := ouija.GetTopVendors(config.topVendors)

	if config.outputJSON {
		output, _ := json.MarshalIndent(vendors, "", "  ")
		fmt.Println(string(output))
	} else {
		for i, vendor := range vendors {
			fmt.Printf("%3d. %-20s (%d OUIs)\n", i+1, vendor.Vendor, vendor.Count)
		}
	}
}

func showDatabaseInfo(config *Config) {
	size, err := ouija.GetDatabaseInfo()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if config.outputJSON {
		info := map[string]interface{}{
			"total_entries": size,
			"source":        "https://www.wireshark.org/download/automated/data/manuf",
		}
		output, _ := json.MarshalIndent(info, "", "  ")
		fmt.Println(string(output))
	} else {
		fmt.Printf("Database Information:\n")
		fmt.Printf("  Total OUI entries: %d\n", size)
		fmt.Printf("  Data source: https://www.wireshark.org/download/automated/data/manuf\n")
	}
}

func runBenchmark(config *Config) {
	testMACs := []string{
		"00:50:56:12:34:56", "A4:5E:60:12:34:56", "00:00:0C:12:34:56",
		"B8:27:EB:12:34:56", "08:00:20:12:34:56", "F0:4D:A2:12:34:56",
		"00:1B:63:12:34:56", "00:21:28:12:34:56", "00:26:BB:12:34:56",
		"DC:A6:32:12:34:56",
	}

	if !config.quiet {
		fmt.Printf("Running benchmark with %d MACs, 1000 iterations...\n", len(testMACs))
	}

	result := ouija.BenchmarkLookup(testMACs, 1000)
	if result == nil {
		fmt.Fprintf(os.Stderr, "Error: Benchmark failed\n")
		os.Exit(1)
	}

	if config.outputJSON {
		output, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(output))
	} else {
		fmt.Print(result.String())
	}
}
