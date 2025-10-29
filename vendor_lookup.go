package ouija

import (
	"fmt"
	"sync"
)

var (
	// ouiDatabase is the in-memory OUI -> Vendor mapping
	ouiDatabase map[string]string

	// once ensures the database is loaded only once
	once sync.Once

	// loadError stores any error during database loading
	loadError error

	// globalFetcher is the global fetcher instance
	globalFetcher *Fetcher

	// globalQuiet controls whether global operations should be quiet
	globalQuiet bool
)

// VendorLookup represents the vendor lookup service
type VendorLookup struct {
	fetcher  *Fetcher
	database map[string]string
	mutex    sync.RWMutex
}

// NewVendorLookup creates a new VendorLookup instance
func NewVendorLookup(config *FetcherConfig) *VendorLookup {
	return &VendorLookup{
		fetcher: NewFetcher(config),
	}
}

// LoadDatabase loads the OUI database
func (vl *VendorLookup) LoadDatabase() error {
	vl.mutex.Lock()
	defer vl.mutex.Unlock()

	// Get the manuf file
	filePath, err := vl.fetcher.GetManufFile()
	if err != nil {
		return fmt.Errorf("failed to get manuf file: %w", err)
	}

	// Parse the file
	database, err := ParseFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to parse manuf file: %w", err)
	}

	vl.database = database
	if !vl.fetcher.config.Quiet {
		fmt.Printf("Loaded %d OUI entries\n", len(database))
	}

	return nil
}

// GetVendor returns the vendor for a given MAC address
func (vl *VendorLookup) GetVendor(mac string) (string, error) {
	// Normalize the MAC address
	normalizedMac, err := normalizeMac(mac)
	if err != nil {
		return "", fmt.Errorf("invalid MAC address: %w", err)
	}

	// Extract the OUI
	oui := extractOUI(normalizedMac)
	if oui == "" {
		return "", fmt.Errorf("failed to extract OUI from MAC address")
	}

	// Check if database is loaded
	vl.mutex.RLock()
	if vl.database == nil {
		vl.mutex.RUnlock()
		// Try to load the database
		if err := vl.LoadDatabase(); err != nil {
			return "", fmt.Errorf("failed to load database: %w", err)
		}
		vl.mutex.RLock()
	}

	// Look up the vendor
	vendor, found := vl.database[oui]
	vl.mutex.RUnlock()

	if !found {
		return "", fmt.Errorf("vendor not found for OUI: %s", oui)
	}

	return vendor, nil
}

// ForceReload forces a reload of the database
func (vl *VendorLookup) ForceReload() error {
	if err := vl.fetcher.ForceUpdate(); err != nil {
		return fmt.Errorf("failed to update manuf file: %w", err)
	}

	return vl.LoadDatabase()
}

// GetDatabaseSize returns the number of entries in the database
func (vl *VendorLookup) GetDatabaseSize() int {
	vl.mutex.RLock()
	defer vl.mutex.RUnlock()

	if vl.database == nil {
		return 0
	}

	return len(vl.database)
}

// SetQuietMode sets the global quiet mode
func SetQuietMode(quiet bool) {
	globalQuiet = quiet
}

// --- Convenience functions for using the global instance ---

// initGlobalDatabase initializes the global database
func initGlobalDatabase() {
	config := NewDefaultFetcherConfig()
	config.Quiet = globalQuiet
	globalFetcher = NewFetcher(config)

	filePath, err := globalFetcher.GetManufFile()
	if err != nil {
		loadError = fmt.Errorf("failed to get manuf file: %w", err)
		return
	}

	ouiDatabase, err = ParseFile(filePath)
	if err != nil {
		loadError = fmt.Errorf("failed to parse manuf file: %w", err)
		return
	}

	if !globalQuiet {
		fmt.Printf("Loaded %d OUI entries into global database\n", len(ouiDatabase))
	}
}

// GetVendor is the main function of the library - looks up the vendor of a MAC address
func GetVendor(mac string) (string, error) {
	// Ensure the database is loaded only once
	once.Do(initGlobalDatabase)

	if loadError != nil {
		return "", loadError
	}

	// Normalize the MAC address
	normalizedMac, err := normalizeMac(mac)
	if err != nil {
		return "", fmt.Errorf("invalid MAC address: %w", err)
	}

	// Extract the OUI (first 6 digits)
	oui := extractOUI(normalizedMac)
	if oui == "" {
		return "", fmt.Errorf("failed to extract OUI from MAC address")
	}

	// Look up in the database
	vendor, found := ouiDatabase[oui]
	if !found {
		return "", fmt.Errorf("vendor not found for OUI: %s", oui)
	}

	return vendor, nil
}

// ReloadDatabase forces a reload of the global database
func ReloadDatabase() error {
	if globalFetcher == nil {
		globalFetcher = NewFetcher(nil)
	}

	if err := globalFetcher.ForceUpdate(); err != nil {
		return fmt.Errorf("failed to update manuf file: %w", err)
	}

	// Reset initialization
	once = sync.Once{}
	loadError = nil
	ouiDatabase = nil

	// Reinitialize
	once.Do(initGlobalDatabase)

	return loadError
}

// GetDatabaseInfo returns information about the global database
func GetDatabaseInfo() (int, error) {
	once.Do(initGlobalDatabase)

	if loadError != nil {
		return 0, loadError
	}

	return len(ouiDatabase), nil
}
