package infrastructure

import (
	//reads the CSV file and parses it into rows
	"encoding/csv"
	//formatted error messages
	"fmt"
	//opens the CSV file (os.Open)
	"os"
	//text to numbers (here: strconv.Atoi converts a skill-count string to an integer)
	"strconv"
	//cleans and compares text (eg. trimming whitespace)
	"strings"

	"mpp-zmyslek/internal/domain"
)

// CSVClassRepository reads class definitions from a CSV file.
type CSVClassRepository struct {
	filePath string
}

// NewCSVClassRepository configures class lookups to read from filePath.
func NewCSVClassRepository(filePath string) *CSVClassRepository {
	return &CSVClassRepository{filePath: filePath}
}

//GetByName reads the class row and parses its skill choices
func (repository *CSVClassRepository) GetByName(name string) (*domain.Class, error) {
	//file and error are assigned the csv file and error (or nil)
	file, err := os.Open(repository.filePath)
	//if error stop program and send error message
	if err != nil {
		// %w formating verb used to wrap another error
		return nil, fmt.Errorf("failed to open class file: %w", err)
	}
	//schedules file.Close() to run when GetByName finishes (no matter if error or success)
	//it closes the file handle and releases system resources
	defer file.Close()

	// csv.NewReader(file) creates a CSV reader for the open file.
	// ReadAll() reads every row.
	// rows becomes a 2D slice, such as [][]string.
	// err contains any CSV-reading error.
	rows, err := csv.NewReader(file).ReadAll()
	//if error stop program and send error message
	if err != nil {
		return nil, fmt.Errorf("failed to read class file: %w", err)
	}

	for index, row := range rows {
		if index == 0 {
			continue
		}
		if len(row) < 6 {
			// %d is a formatting verb for an integer 
			//example for index == 2: "error invalid class row 3"
			return nil, fmt.Errorf("invalid class row %d", index + 1)
		}
		if domain.Normalize(row[0]) != domain.Normalize(name) {
			continue
		}
		//column 5 -> skill_choice_count
		choiceCount, err := strconv.Atoi(strings.TrimSpace(row[5]))
		if err != nil {
			return nil, fmt.Errorf("invalid skill choice count on class row %d: %w", index + 1, err)
		}
		//splitOptions(row[4]) converts row[4] (skill options) into a cleaned slice of strings
		return domain.NewClass(strings.TrimSpace(row[0]), splitOptions(row[4]), choiceCount), nil
	}
	return nil, fmt.Errorf("class %q not found", name)
}

// splitOptions converts the semicolon-separated CSV skill list into normalized names.
func splitOptions(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ";")
	options := make([]string, 0, len(parts))
	for _, part := range parts {
		if option := strings.ToLower(strings.TrimSpace(part)); option != "" {
			options = append(options, option)
		}
	}
	return options
}