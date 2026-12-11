package config

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

// LoadDotEnv READS A ".env" FILE INTO ENVIRONMENT VARIABLES, A MISSING FILE IS NOT AN ERROR
func LoadDotEnv(path string) error {
	// OPEN THE FILE
	f, err := os.Open(path)
	// TREAT MISSING FILE AS SUCCESS BECAUSE ENVIRONMENT CAN COME FROM THE SYSTEM
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()

	// READ FILE LINE BY LINE
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// SKIP EMPTY LINE AND COMMENT
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// SPLIT LINE INTO KEY AND VALUE
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		// SET ENVIRONMENT VARIABLE ONLY WHEN IT IS NOT SET YET
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
	return scanner.Err()
}
