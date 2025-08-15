package parser

import (
	"bufio"
	"os"
	"strings"
)

func LoadKinds(filepath string) ([]string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var kinds []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			kinds = append(kinds, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return kinds, nil
}
