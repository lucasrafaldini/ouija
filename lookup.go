// Package ouija provides efficient parallel MAC address to vendor lookup functionality.
//
// This package enables fast, concurrent lookups of MAC address vendors using the IEEE OUI
// (Organizationally Unique Identifier) database. It automatically downloads and caches the
// latest OUI data from ieee.org and provides various lookup and search capabilities.
//
// Basic usage:
//
//	vendor, err := ouija.LookupVendor("00:50:56:12:34:56")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Vendor: %s\n", vendor)
//
// For multiple MAC addresses, use the parallel lookup function:
//
//	macs := []string{"00:50:56:12:34:56", "A4:5E:60:12:34:56"}
//	results := ouija.LookupVendors(macs)
//	for _, result := range results {
//	    if result.Error != nil {
//	        fmt.Printf("Error for %s: %v\n", result.MAC, result.Error)
//	    } else {
//	        fmt.Printf("%s -> %s\n", result.MAC, result.Vendor)
//	    }
//	}
package ouija

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// LookupResult represents the result of a MAC address lookup operation
type LookupResult struct {
	MAC    string `json:"mac"`
	Vendor string `json:"vendor"`
	Error  error  `json:"error,omitempty"`
}

// VendorInfo contains detailed information about a vendor
type VendorInfo struct {
	Vendor string   `json:"vendor"`
	OUIs   []string `json:"ouis"`
	Count  int      `json:"count"`
}

// BenchmarkResult contains performance benchmark data
type BenchmarkResult struct {
	TotalMACs      int           `json:"total_macs"`
	Iterations     int           `json:"iterations"`
	TotalQueries   int           `json:"total_queries"`
	SequentialTime time.Duration `json:"sequential_time"`
	ParallelTime   time.Duration `json:"parallel_time"`
	SequentialQPS  float64       `json:"sequential_qps"`
	ParallelQPS    float64       `json:"parallel_qps"`
	Speedup        float64       `json:"speedup"`
}

// String returns a formatted string representation of the benchmark results
func (br *BenchmarkResult) String() string {
	return fmt.Sprintf("Benchmark Results:\n"+
		"  Total MACs: %d\n"+
		"  Iterations: %d\n"+
		"  Total Queries: %d\n"+
		"  Sequential: %.2f μs (%.2f QPS)\n"+
		"  Parallel: %.2f μs (%.2f QPS)\n"+
		"  Speedup: %.2fx\n",
		br.TotalMACs,
		br.Iterations,
		br.TotalQueries,
		float64(br.SequentialTime.Nanoseconds())/1000,
		br.SequentialQPS,
		float64(br.ParallelTime.Nanoseconds())/1000,
		br.ParallelQPS,
		br.Speedup)
}

// ReverseIndex maintains optimized indexes for fast vendor searches
type ReverseIndex struct {
	vendorToOUIs map[string][]string // Vendor -> list of OUIs
	vendorLower  map[string]string   // vendor lowercase -> original vendor name
	mutex        sync.RWMutex
	initialized  bool
}

var (
	reverseIndex     *ReverseIndex
	reverseIndexOnce sync.Once
)

// initReverseIndex initializes the reverse index for vendor lookups
func initReverseIndex() {
	reverseIndex = &ReverseIndex{
		vendorToOUIs: make(map[string][]string),
		vendorLower:  make(map[string]string),
	}

	// Ensure main database is loaded
	once.Do(initGlobalDatabase)

	if loadError != nil {
		return
	}

	reverseIndex.mutex.Lock()
	defer reverseIndex.mutex.Unlock()

	// Build vendor -> OUIs mapping
	for oui, vendor := range ouiDatabase {
		reverseIndex.vendorToOUIs[vendor] = append(reverseIndex.vendorToOUIs[vendor], oui)
		reverseIndex.vendorLower[strings.ToLower(vendor)] = vendor
	}

	// Sort OUI lists for each vendor for consistent results
	for vendor := range reverseIndex.vendorToOUIs {
		sort.Strings(reverseIndex.vendorToOUIs[vendor])
	}

	reverseIndex.initialized = true
	fmt.Printf("Reverse index built with %d vendors\n", len(reverseIndex.vendorToOUIs))
}

// LookupVendor performs a lookup and returns a LookupResult
func LookupVendor(mac string) (*LookupResult, error) {
	vendor, err := GetVendor(mac)
	result := &LookupResult{
		MAC:    mac,
		Vendor: vendor,
		Error:  err,
	}
	return result, err
}

// LookupVendors performs parallel lookup of multiple MAC addresses
func LookupVendors(macs []string) []*LookupResult {
	if len(macs) == 0 {
		return nil
	}

	// Use number of CPUs for optimal concurrency
	numWorkers := runtime.NumCPU()
	if len(macs) < numWorkers {
		numWorkers = len(macs)
	}

	// Create channels for work distribution
	macChan := make(chan string, len(macs))
	results := make(chan *LookupResult, len(macs))

	// Start worker goroutines
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for mac := range macChan {
				vendor, err := GetVendor(mac)
				results <- &LookupResult{
					MAC:    mac,
					Vendor: vendor,
					Error:  err,
				}
			}
		}()
	}

	// Send work to workers
	go func() {
		defer close(macChan)
		for _, mac := range macs {
			macChan <- mac
		}
	}()

	// Close results channel when all workers finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results and maintain original order
	resultMap := make(map[string]*LookupResult)
	for result := range results {
		resultMap[result.MAC] = result
	}

	// Create ordered results slice matching input order
	orderedResults := make([]*LookupResult, len(macs))
	for i, mac := range macs {
		if result, exists := resultMap[mac]; exists {
			orderedResults[i] = result
		} else {
			orderedResults[i] = &LookupResult{
				MAC:   mac,
				Error: fmt.Errorf("lookup failed for MAC: %s", mac),
			}
		}
	}

	return orderedResults
}

// LookupVendorsWithTimeout performs parallel lookup with a timeout
func LookupVendorsWithTimeout(macs []string, timeout time.Duration) []*LookupResult {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return LookupVendorsWithContext(ctx, macs)
}

// LookupVendorsWithContext performs parallel lookup with context control
func LookupVendorsWithContext(ctx context.Context, macs []string) []*LookupResult {
	if len(macs) == 0 {
		return nil
	}

	results := make([]*LookupResult, len(macs))
	var wg sync.WaitGroup

	for index, mac := range macs {
		wg.Add(1)
		go func(i int, macAddr string) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				results[i] = &LookupResult{
					MAC:   macAddr,
					Error: ctx.Err(),
				}
				return
			default:
				vendor, err := GetVendor(macAddr)
				results[i] = &LookupResult{
					MAC:    macAddr,
					Vendor: vendor,
					Error:  err,
				}
			}
		}(index, mac)
	}

	wg.Wait()
	return results
}

// FindVendor finds a vendor by exact name match
func FindVendor(vendorName string) (*VendorInfo, error) {
	reverseIndexOnce.Do(initReverseIndex)

	if !reverseIndex.initialized {
		return nil, fmt.Errorf("reverse index not initialized")
	}

	reverseIndex.mutex.RLock()
	defer reverseIndex.mutex.RUnlock()

	ouis, exists := reverseIndex.vendorToOUIs[vendorName]
	if !exists {
		return nil, fmt.Errorf("vendor not found: %s", vendorName)
	}

	// Format OUIs as MAC prefixes
	formattedOUIs := make([]string, len(ouis))
	for i, oui := range ouis {
		formattedOUIs[i] = fmt.Sprintf("%s:xx:xx:xx",
			strings.Join([]string{oui[0:2], oui[2:4], oui[4:6]}, ":"))
	}

	return &VendorInfo{
		Vendor: vendorName,
		OUIs:   formattedOUIs,
		Count:  len(ouis),
	}, nil
}

// FindVendors finds multiple vendors by exact name matches
func FindVendors(vendorNames []string) []*VendorInfo {
	results := make([]*VendorInfo, len(vendorNames))

	for i, vendorName := range vendorNames {
		vendorInfo, err := FindVendor(vendorName)
		if err == nil {
			results[i] = vendorInfo
		}
	}

	return results
}

// GetMACsForVendor returns all MAC prefixes for a given vendor
func GetMACsForVendor(vendorName string) ([]string, error) {
	vendorInfo, err := FindVendor(vendorName)
	if err != nil {
		return nil, err
	}
	return vendorInfo.OUIs, nil
}

// SearchVendors searches for vendors matching a pattern (case-insensitive)
func SearchVendors(pattern string) []*VendorInfo {
	reverseIndexOnce.Do(initReverseIndex)

	if !reverseIndex.initialized {
		return nil
	}

	reverseIndex.mutex.RLock()
	defer reverseIndex.mutex.RUnlock()

	pattern = strings.ToLower(pattern)
	var results []*VendorInfo

	for vendorLower, vendorOriginal := range reverseIndex.vendorLower {
		if strings.Contains(vendorLower, pattern) {
			if ouis, exists := reverseIndex.vendorToOUIs[vendorOriginal]; exists {
				// Format OUIs as MAC prefixes
				formattedOUIs := make([]string, len(ouis))
				for i, oui := range ouis {
					formattedOUIs[i] = fmt.Sprintf("%s:xx:xx:xx",
						strings.Join([]string{oui[0:2], oui[2:4], oui[4:6]}, ":"))
				}

				results = append(results, &VendorInfo{
					Vendor: vendorOriginal,
					OUIs:   formattedOUIs,
					Count:  len(ouis),
				})
			}
		}
	}

	// Sort results by vendor name
	sort.Slice(results, func(i, j int) bool {
		return results[i].Vendor < results[j].Vendor
	})

	return results
}

// GetTopVendors returns the top N vendors by number of OUIs
func GetTopVendors(limit int) []*VendorInfo {
	reverseIndexOnce.Do(initReverseIndex)

	if !reverseIndex.initialized {
		return nil
	}

	reverseIndex.mutex.RLock()
	defer reverseIndex.mutex.RUnlock()

	var vendorInfos []*VendorInfo
	for vendor, ouis := range reverseIndex.vendorToOUIs {
		// Format OUIs as MAC prefixes
		formattedOUIs := make([]string, len(ouis))
		for i, oui := range ouis {
			formattedOUIs[i] = fmt.Sprintf("%s:xx:xx:xx",
				strings.Join([]string{oui[0:2], oui[2:4], oui[4:6]}, ":"))
		}

		vendorInfos = append(vendorInfos, &VendorInfo{
			Vendor: vendor,
			OUIs:   formattedOUIs,
			Count:  len(ouis),
		})
	}

	// Sort by count (descending) then by name (ascending)
	sort.Slice(vendorInfos, func(i, j int) bool {
		if vendorInfos[i].Count == vendorInfos[j].Count {
			return vendorInfos[i].Vendor < vendorInfos[j].Vendor
		}
		return vendorInfos[i].Count > vendorInfos[j].Count
	})

	// Apply limit
	if limit > 0 && limit < len(vendorInfos) {
		vendorInfos = vendorInfos[:limit]
	}

	return vendorInfos
}

// BenchmarkLookup performs performance benchmarking of lookup operations
func BenchmarkLookup(macs []string, iterations int) *BenchmarkResult {
	if len(macs) == 0 || iterations <= 0 {
		return &BenchmarkResult{}
	}

	totalQueries := len(macs) * iterations

	// Benchmark sequential lookups
	startTime := time.Now()
	for i := 0; i < iterations; i++ {
		for _, mac := range macs {
			GetVendor(mac)
		}
	}
	sequentialTime := time.Since(startTime)

	// Benchmark parallel lookups
	startTime = time.Now()
	for i := 0; i < iterations; i++ {
		LookupVendors(macs)
	}
	parallelTime := time.Since(startTime)

	// Calculate QPS (Queries Per Second)
	sequentialQPS := float64(totalQueries) / sequentialTime.Seconds()
	parallelQPS := float64(totalQueries) / parallelTime.Seconds()

	// Calculate speedup
	speedup := float64(sequentialTime) / float64(parallelTime)

	return &BenchmarkResult{
		TotalMACs:      len(macs),
		Iterations:     iterations,
		TotalQueries:   totalQueries,
		SequentialTime: sequentialTime,
		ParallelTime:   parallelTime,
		SequentialQPS:  sequentialQPS,
		ParallelQPS:    parallelQPS,
		Speedup:        speedup,
	}
}
