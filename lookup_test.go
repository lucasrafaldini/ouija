package ouija

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestLookupVendor(t *testing.T) {
	testMACs := map[string]string{
		"00:50:56:12:34:56": "VMware",
		"A4:5E:60:12:34:56": "Apple",
		"00:00:0C:12:34:56": "Cisco",
	}

	for mac, expectedVendor := range testMACs {
		result, err := LookupVendor(mac)

		if err != nil {
			t.Errorf("LookupVendor(%s) failed: %v", mac, err)
			continue
		}

		if result.MAC != mac {
			t.Errorf("Expected MAC %s, got %s", mac, result.MAC)
		}

		if result.Vendor != expectedVendor {
			t.Errorf("Expected vendor %s, got %s", expectedVendor, result.Vendor)
		}

		if result.Error != nil {
			t.Errorf("Unexpected error in result: %v", result.Error)
		}
	}
}

func TestLookupVendors(t *testing.T) {
	macs := []string{
		"00:50:56:12:34:56", // VMware
		"A4:5E:60:12:34:56", // Apple
		"00:00:0C:12:34:56", // Cisco
		"invalid-mac",       // Invalid
	}

	results := LookupVendors(macs)

	if len(results) != len(macs) {
		t.Errorf("Expected %d results, got %d", len(macs), len(results))
	}

	// Check valid MACs
	expectedVendors := []string{"VMware", "Apple", "Cisco"}
	for i := 0; i < 3; i++ {
		if results[i].Error != nil {
			t.Errorf("Unexpected error for valid MAC %s: %v", macs[i], results[i].Error)
		}
		if results[i].Vendor != expectedVendors[i] {
			t.Errorf("Expected vendor %s, got %s", expectedVendors[i], results[i].Vendor)
		}
	}

	// Check invalid MAC
	if results[3].Error == nil {
		t.Error("Expected error for invalid MAC, got none")
	}
}

func TestLookupVendorsWithTimeout(t *testing.T) {
	macs := []string{
		"00:50:56:12:34:56",
		"A4:5E:60:12:34:56",
	}

	// Test with reasonable timeout
	results := LookupVendorsWithTimeout(macs, 5*time.Second)

	if len(results) != len(macs) {
		t.Errorf("Expected %d results, got %d", len(macs), len(results))
	}

	for i, result := range results {
		if result.Error != nil {
			t.Errorf("Unexpected error for MAC %s: %v", macs[i], result.Error)
		}
	}

	// Test with very short timeout (should still work for cached data)
	results = LookupVendorsWithTimeout(macs, 1*time.Nanosecond)

	if len(results) != len(macs) {
		t.Errorf("Expected %d results, got %d", len(macs), len(results))
	}
}

func TestLookupVendorsWithContext(t *testing.T) {
	macs := []string{
		"00:50:56:12:34:56",
		"A4:5E:60:12:34:56",
	}

	// Test with normal context
	ctx := context.Background()
	results := LookupVendorsWithContext(ctx, macs)

	if len(results) != len(macs) {
		t.Errorf("Expected %d results, got %d", len(macs), len(results))
	}

	// Test with cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	results = LookupVendorsWithContext(ctx, macs)

	if len(results) != len(macs) {
		t.Errorf("Expected %d results, got %d", len(macs), len(results))
	}

	// Some results might have context cancellation errors
	hasError := false
	for _, result := range results {
		if result.Error == context.Canceled {
			hasError = true
			break
		}
	}

	if !hasError {
		t.Log("Note: Context cancellation might not affect results if lookups are very fast")
	}
}

func TestFindVendor(t *testing.T) {
	testCases := []string{
		"Apple",
		"Cisco",
		"VMware",
	}

	for _, vendorName := range testCases {
		vendor, err := FindVendor(vendorName)

		if err != nil {
			t.Errorf("FindVendor(%s) failed: %v", vendorName, err)
			continue
		}

		if vendor.Vendor == "" {
			t.Errorf("Empty vendor name returned for %s", vendorName)
		}

		if vendor.Count == 0 {
			t.Errorf("No OUIs found for vendor %s", vendorName)
		}

		if len(vendor.OUIs) != vendor.Count {
			t.Errorf("OUI count mismatch: expected %d, got %d", vendor.Count, len(vendor.OUIs))
		}
	}

	// Test non-existent vendor
	_, err := FindVendor("NonExistentVendor123")
	if err == nil {
		t.Error("Expected error for non-existent vendor, got none")
	}
}

func TestFindVendors(t *testing.T) {
	vendorNames := []string{
		"Apple",
		"Cisco",
		"NonExistentVendor123",
		"VMware",
	}

	results := FindVendors(vendorNames)

	if len(results) != len(vendorNames) {
		t.Errorf("Expected %d results, got %d", len(vendorNames), len(results))
	}

	// Check that valid vendors were found
	validCount := 0
	for i, result := range results {
		if i == 2 { // NonExistentVendor123
			if result != nil {
				t.Errorf("Expected nil result for non-existent vendor, got %v", result)
			}
		} else {
			if result != nil {
				validCount++
			}
		}
	}

	if validCount < 3 {
		t.Errorf("Expected at least 3 valid vendors, got %d", validCount)
	}
}

func TestGetMACsForVendor(t *testing.T) {
	vendorNames := []string{
		"Apple",
		"Cisco",
		"VMware",
	}

	for _, vendorName := range vendorNames {
		macs, err := GetMACsForVendor(vendorName)

		if err != nil {
			t.Errorf("GetMACsForVendor(%s) failed: %v", vendorName, err)
			continue
		}

		if len(macs) == 0 {
			t.Errorf("No MACs found for vendor %s", vendorName)
			continue
		}

		// Check MAC format
		for _, mac := range macs {
			if len(mac) != 17 { // "00:11:22:xx:xx:xx" format
				t.Errorf("Invalid MAC format: %s", mac)
			}
		}
	}
}

func TestSearchVendors(t *testing.T) {
	testCases := []struct {
		pattern  string
		expected int // minimum expected results
	}{
		{"apple", 1},
		{"cisco", 1},
		{"micro", 2}, // Should match Microsoft, Microchip, etc.
		{"xyz123nonexistent", 0},
	}

	for _, tc := range testCases {
		results := SearchVendors(tc.pattern)

		if tc.expected == 0 {
			if len(results) != 0 {
				t.Errorf("Expected no results for pattern %s, got %d", tc.pattern, len(results))
			}
		} else {
			if len(results) < tc.expected {
				t.Errorf("Expected at least %d results for pattern %s, got %d", tc.expected, tc.pattern, len(results))
			}
		}

		// Verify all results contain the pattern
		for _, result := range results {
			if !containsIgnoreCase(result.Vendor, tc.pattern) {
				t.Errorf("Result %s does not contain pattern %s", result.Vendor, tc.pattern)
			}
		}
	}
}

func TestGetTopVendors(t *testing.T) {
	limits := []int{5, 10, 0} // 0 means no limit

	for _, limit := range limits {
		results := GetTopVendors(limit)

		if limit > 0 && len(results) > limit {
			t.Errorf("Expected at most %d results, got %d", limit, len(results))
		}

		// Verify results are sorted by count (descending)
		for i := 1; i < len(results); i++ {
			if results[i-1].Count < results[i].Count {
				t.Errorf("Results not properly sorted: %d < %d at positions %d, %d",
					results[i-1].Count, results[i].Count, i-1, i)
			}
		}
	}
}

func TestBenchmarkLookup(t *testing.T) {
	macs := []string{
		"00:50:56:12:34:56",
		"A4:5E:60:12:34:56",
		"00:00:0C:12:34:56",
	}

	result := BenchmarkLookup(macs, 10)

	if result == nil {
		t.Error("BenchmarkLookup returned nil")
		return
	}

	if result.TotalMACs != len(macs) {
		t.Errorf("Expected TotalMACs %d, got %d", len(macs), result.TotalMACs)
	}

	if result.Iterations != 10 {
		t.Errorf("Expected Iterations 10, got %d", result.Iterations)
	}

	if result.TotalQueries != len(macs)*10 {
		t.Errorf("Expected TotalQueries %d, got %d", len(macs)*10, result.TotalQueries)
	}

	if result.SequentialTime <= 0 {
		t.Error("SequentialTime should be positive")
	}

	if result.ParallelTime <= 0 {
		t.Error("ParallelTime should be positive")
	}

	if result.SequentialQPS <= 0 {
		t.Error("SequentialQPS should be positive")
	}

	if result.ParallelQPS <= 0 {
		t.Error("ParallelQPS should be positive")
	}

	if result.Speedup <= 0 {
		t.Error("Speedup should be positive")
	}

	// Log the benchmark results
	t.Logf("Benchmark Results: %s", result.String())
}

// Helper function for case-insensitive contains check
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		len(substr) > 0 &&
		(s == substr ||
			strings.Contains(strings.ToLower(s), strings.ToLower(substr)))
}

// Benchmark tests
func BenchmarkLookupVendor(b *testing.B) {
	mac := "00:50:56:12:34:56"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LookupVendor(mac)
	}
}

func BenchmarkLookupVendors10(b *testing.B) {
	macs := make([]string, 10)
	for i := 0; i < 10; i++ {
		macs[i] = fmt.Sprintf("00:50:56:12:34:%02d", i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LookupVendors(macs)
	}
}

func BenchmarkLookupVendors100(b *testing.B) {
	macs := make([]string, 100)
	for i := 0; i < 100; i++ {
		macs[i] = fmt.Sprintf("00:50:56:12:%02d:%02d", i/256, i%256)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LookupVendors(macs)
	}
}

func BenchmarkSearchVendors(b *testing.B) {
	pattern := "apple"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SearchVendors(pattern)
	}
}
