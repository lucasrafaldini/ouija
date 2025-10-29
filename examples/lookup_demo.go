package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/lucasrafaldini/ouija"
)

func main() {
	fmt.Println("OUIja - Parallel MAC Lookup Demo")
	fmt.Println("=================================")
	fmt.Println()

	// Example MAC addresses
	testMACs := []string{
		"00:50:56:12:34:56", // VMware
		"A4:5E:60:12:34:56", // Apple
		"00:00:0C:12:34:56", // Cisco
		"B8:27:EB:12:34:56", // Raspberry Pi
		"08:00:20:12:34:56", // Oracle/Sun
		"F0:4D:A2:12:34:56", // Dell
	}

	// 1. Single MAC lookup
	fmt.Println("1. Single MAC Lookup:")
	vendor, err := ouija.GetVendor("00:50:56:12:34:56")
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Printf("   00:50:56:12:34:56 → %s\n", vendor)
	}
	fmt.Println()

	// 2. Parallel MAC lookup
	fmt.Println("2. Parallel MAC Lookup:")
	results := ouija.LookupVendors(testMACs)
	for _, result := range results {
		if result.Error != nil {
			fmt.Printf("   %s → Error: %v\n", result.MAC, result.Error)
		} else {
			fmt.Printf("   %s → %s\n", result.MAC, result.Vendor)
		}
	}
	fmt.Println()

	// 3. Parallel lookup with timeout
	fmt.Println("3. Parallel Lookup with Timeout (5s):")
	resultsWithTimeout := ouija.LookupVendorsWithTimeout(testMACs[:3], 5*time.Second)
	for _, result := range resultsWithTimeout {
		if result.Error != nil {
			fmt.Printf("   %s → Error: %v\n", result.MAC, result.Error)
		} else {
			fmt.Printf("   %s → %s\n", result.MAC, result.Vendor)
		}
	}
	fmt.Println()

	// 4. Parallel lookup with context
	fmt.Println("4. Parallel Lookup with Context:")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resultsWithContext := ouija.LookupVendorsWithContext(ctx, testMACs[:3])
	for _, result := range resultsWithContext {
		if result.Error != nil {
			fmt.Printf("   %s → Error: %v\n", result.MAC, result.Error)
		} else {
			fmt.Printf("   %s → %s\n", result.MAC, result.Vendor)
		}
	}
	fmt.Println()

	// 5. Reverse lookup: Vendor → MACs
	fmt.Println("5. Reverse Lookup (Vendor → MAC prefixes):")
	vendors := []string{"Apple", "VMware", "Cisco"}
	for _, vendorName := range vendors {
		macs, err := ouija.GetMACsForVendor(vendorName)
		if err != nil {
			fmt.Printf("   %s → Error: %v\n", vendorName, err)
		} else {
			fmt.Printf("   %s → %d prefixes", vendorName, len(macs))
			if len(macs) > 0 {
				fmt.Printf(" (e.g., %s)", macs[0])
			}
			fmt.Println()
		}
	}
	fmt.Println()

	// 6. Search vendors by pattern
	fmt.Println("6. Search Vendors by Pattern:")
	searchResults := ouija.SearchVendors("apple")
	fmt.Printf("   Found %d vendors matching 'apple':\n", len(searchResults))
	for _, vendor := range searchResults {
		fmt.Printf("   - %s (%d OUIs)\n", vendor.Vendor, vendor.Count)
	}
	fmt.Println()

	// 7. Get top vendors
	fmt.Println("7. Top 5 Vendors (by OUI count):")
	topVendors := ouija.GetTopVendors(5)
	for i, vendor := range topVendors {
		fmt.Printf("   %d. %s (%d OUIs)\n", i+1, vendor.Vendor, vendor.Count)
	}
	fmt.Println()

	// 8. Performance benchmark
	fmt.Println("8. Performance Benchmark:")
	benchmarkResult := ouija.BenchmarkLookup(testMACs[:3], 100)
	fmt.Printf("   Sequential: %.2f μs (%.0f QPS)\n",
		float64(benchmarkResult.SequentialTime.Nanoseconds())/1000,
		benchmarkResult.SequentialQPS)
	fmt.Printf("   Parallel:   %.2f μs (%.0f QPS)\n",
		float64(benchmarkResult.ParallelTime.Nanoseconds())/1000,
		benchmarkResult.ParallelQPS)
	fmt.Printf("   Speedup:    %.2fx\n", benchmarkResult.Speedup)
	fmt.Println()

	// 9. Database info
	fmt.Println("9. Database Information:")
	dbSize, err := ouija.GetDatabaseInfo()
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Printf("   Loaded %d OUI entries\n", dbSize)
	}

	fmt.Println()
	fmt.Println("Demo completed! Try modifying the MAC addresses and vendor names above.")
}
