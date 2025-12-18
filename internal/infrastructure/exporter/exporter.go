package exporter

import (
	"os"
	"path/filepath"
	"reflect"

	"github.com/xuri/excelize/v2"
)

// ExportToExcel exports the data from ReadRows to an Excel file
func ExportToExcel[T any](data []T, filename string) error {
	// Ensure the "doc" folder exists in the root project directory
	docFolder := filepath.Join(".", "doc")
	if _, err := os.Stat(docFolder); os.IsNotExist(err) {
		if err := os.Mkdir(docFolder, os.ModePerm); err != nil {
			return err
		}
	}

	// Full path to save the Excel file
	fullPath := filepath.Join(docFolder, filename)

	f := excelize.NewFile()
	defer f.Close()

	// Create a new sheet
	sheetName := "Sheet1"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}
	f.SetActiveSheet(index)

	// Write headers
	if len(data) > 0 {
		firstRow := data[0]
		val := reflect.ValueOf(firstRow)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}

		headers := make([]string, val.NumField())
		for i := 0; i < val.NumField(); i++ {
			field := val.Type().Field(i)
			headers[i] = field.Name
		}

		for col, header := range headers {
			cell, _ := excelize.CoordinatesToCellName(col+1, 1)
			f.SetCellValue(sheetName, cell, header)
		}

		// Write data rows
		for rowIdx, item := range data {
			val := reflect.ValueOf(item)
			if val.Kind() == reflect.Ptr {
				val = val.Elem()
			}

			for colIdx := 0; colIdx < val.NumField(); colIdx++ {
				field := val.Field(colIdx)
				cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2)
				f.SetCellValue(sheetName, cell, field.Interface())
			}
		}
	}

	// Save the Excel file
	if err := f.SaveAs(fullPath); err != nil {
		return err
	}

	return nil
}
