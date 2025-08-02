package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/fatih/color"
	"github.com/gkoos/skyline/skyline"
)

type Config struct {
	InputFile  string
	OutputFile string
	Dim1       int
	Dim2       int
	Dim1Pref   string
	Dim2Pref   string
	Algorithm  string
}

func main() {
	start := time.Now()

	config, err := parseArgs()

	if err != nil {
		color.Red("Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	run(config)

	elapsed := time.Since(start)
	color.Green("✓ Completed in %v", elapsed)
}

func run(config *Config) {
	data, err := readCSV(config.InputFile, config.Dim1, config.Dim2)
	if err != nil {
		color.Red("Error reading CSV: %v\n", err)
		return
	}

	result, err := computeSkyline(data, config)
	if err != nil {
		color.Red("Error calculating skyline: %v\n", err)
		return
	}

	err = writeOutputCSV(config.OutputFile, data, result, config)
	if err != nil {
		color.Red("Error writing output CSV: %v\n", err)
		return
	}

	color.Green("Skyline calculation completed!")
}

func parseArgs() (*Config, error) {
	inputFile := flag.String("input", "", "Path to the input CSV file - required")
	outputFile := flag.String("output", "", "Path to the output CSV file - required")
	d1 := flag.Int("dim1", -1, "Index of Dimension 1 (e.g., 0 for the first column) - required")
	d2 := flag.Int("dim2", -1, "Index of Dimension 2 (e.g., 1 for the second column) - required")
	d1Pref := flag.String("dim1pref", "min", "Preference for Dimension 1 (min|max)")
	d2Pref := flag.String("dim2pref", "min", "Preference for Dimension 2 (min|max)")
	algorithm := flag.String("algo", "bnl", "Skyline algorithm to use (bnl|dnc|skytree)")

	flag.Parse()

	// Validation
	if *inputFile == "" || *outputFile == "" {
		return nil, fmt.Errorf("input and output file paths must be specified")
	}
	if *d1 < 0 || *d2 < 0 {
		return nil, fmt.Errorf("dimensions must be specified (>= 0)")
	}
	if *d1Pref != "min" && *d1Pref != "max" {
		return nil, fmt.Errorf("invalid preference for Dimension 1: %s (must be 'min' or 'max')", *d1Pref)
	}
	if *d2Pref != "min" && *d2Pref != "max" {
		return nil, fmt.Errorf("invalid preference for Dimension 2: %s (must be 'min' or 'max')", *d2Pref)
	}
	if *algorithm != "bnl" && *algorithm != "dnc" && *algorithm != "skytree" {
		return nil, fmt.Errorf("invalid algorithm: %s (must be 'bnl', 'dnc', or 'skytree')", *algorithm)
	}

	return &Config{
		InputFile:  *inputFile,
		OutputFile: *outputFile,
		Dim1:       *d1,
		Dim2:       *d2,
		Dim1Pref:   *d1Pref,
		Dim2Pref:   *d2Pref,
		Algorithm:  *algorithm,
	}, nil
}

func readCSV(filePath string, dim1 int, dim2 int) ([][]string, error) {
	// Open the CSV file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Create CSV reader
	reader := csv.NewReader(file)

	var result [][]string
	recordCount := 0

	// Read records one by one to save memory
	for {
		record, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, fmt.Errorf("error reading CSV: %v", err)
		}

		// Check dimensions on first record
		if recordCount == 0 {
			if len(record) <= dim1 || len(record) <= dim2 {
				return nil, fmt.Errorf("dimension indices out of range: file has %d columns, requested dims %d and %d",
					len(record), dim1, dim2)
			}
		}

		// Extract only the specified dimensions
		result = append(result, []string{record[dim1], record[dim2]})
		recordCount++
	}

	// Check if file was empty
	if recordCount == 0 {
		return nil, fmt.Errorf("CSV file is empty")
	}

	return result, nil
}

func computeSkyline(data [][]string, config *Config) ([]skyline.Point, error) {
	// Make sure there's data
	if len(data) <= 1 {
		return nil, fmt.Errorf("not enough data for skyline calculation (need at least 2 rows including header)")
	}

	// Prepare data for skyline calculation (skip header)
	rawData := data[1:]

	// Convert string data to skyline.Point format
	var points []skyline.Point
	for _, row := range rawData {
		// Convert strings to float64
		val1, err1 := strconv.ParseFloat(row[0], 64)
		val2, err2 := strconv.ParseFloat(row[1], 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("error parsing numeric values in row: %v", row)
		}
		points = append(points, skyline.Point{val1, val2})
	}

	// Set up preferences from config
	var prefs skyline.Preference
	if config.Dim1Pref == "min" {
		prefs = append(prefs, skyline.Min)
	} else {
		prefs = append(prefs, skyline.Max)
	}
	if config.Dim2Pref == "min" {
		prefs = append(prefs, skyline.Min)
	} else {
		prefs = append(prefs, skyline.Max)
	}

	// Calculate skyline
	return skyline.Skyline(points, nil, prefs, config.Algorithm)
}

func writeOutputCSV(filePath string, originalData [][]string, skylinePoints []skyline.Point, config *Config) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("error creating file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{originalData[0][0], originalData[0][1], "skyline"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("error writing header: %v", err)
	}

	// Convert skyline points to a map for quick lookup
	skylineMap := make(map[string]bool)
	for _, point := range skylinePoints {
		key := fmt.Sprintf("%.6f,%.6f", point[0], point[1])
		skylineMap[key] = true
	}

	// Write data rows
	for i := 1; i < len(originalData); i++ {
		row := originalData[i]

		// Parse the values
		val1, err1 := strconv.ParseFloat(row[0], 64)
		val2, err2 := strconv.ParseFloat(row[1], 64)
		if err1 != nil || err2 != nil {
			continue // Skip invalid rows
		}

		key := fmt.Sprintf("%.6f,%.6f", val1, val2)
		isSkyline := "false"
		if skylineMap[key] {
			isSkyline = "true"
		}

		record := []string{row[0], row[1], isSkyline}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("error writing record: %v", err)
		}
	}

	return nil
}
