package reader

import (
	"bufio"
	"os"
)

// ReadStdin читает строки из stdin и возвращает слайс строк
func ReadStdin() ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

// ReadLines читает строки из файла filename и возвращает слайс строк.
func ReadLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {

	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}
