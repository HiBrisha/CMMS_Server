package exporter

// Config holds the configuration details for exporting data to Excel
type Config struct {
	FilePath    string // Path to save the exported Excel file
	SheetName   string // Name of the sheet in the Excel file
	AutoFilter  bool   // Whether to apply auto-filter to the sheet
	ColumnWidth int    // Default column width for the sheet
}

// DefaultConfig provides default values for the exporter configuration
func DefaultConfig() Config {
	return Config{
		FilePath:    "export.xlsx", // Default file name
		SheetName:   "Sheet1",      // Default sheet name
		AutoFilter:  true,          // Enable auto-filter by default
		ColumnWidth: 20,            // Default column width
	}
}
