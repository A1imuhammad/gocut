package cut

import (
	"fmt"
	"strconv"
	"strings"

	"mycut/internal/flags"
)

func fieldsFlag(f flags.Flags, line string) (string, error) {
	parts := strings.Split(line, f.Delimiter)

	wanted, err := parseFields(f.Fields)
	if err != nil {
		return "", err
	}

	var selected []string
	for _, i := range wanted {
		if i-1 >= 0 && i-1 < len(parts) {
			selected = append(selected, parts[i-1])
		}
	}
	return strings.Join(selected, f.Delimiter), nil

}

func parseFields(spec string) ([]int, error) {
	var result []int
	ranges := strings.Split(spec, ",") // разбиваем на диапазоны по запятой
	for _, r := range ranges {
		if strings.Contains(r, "-") { // если есть "-" (например, 1-3)
			bounds := strings.Split(r, "-") // разбиваем и превращаем в числа
			if len(bounds) != 2 {
				return nil, fmt.Errorf("неверный диапазон: %s", r)
			}
			start, err := strconv.Atoi(bounds[0])
			if err != nil {
				return nil, fmt.Errorf("некорректное число в диапазоне %q: %v", bounds[0], err)
			}
			end, err := strconv.Atoi(bounds[1])
			if err != nil {
				return nil, fmt.Errorf("некорректное число в диапазоне %q: %v", bounds[1], err)
			}

			if start > end {
				return nil, fmt.Errorf("начало диапазона больше конца: %s", r)
			}

			for i := start; i <= end; i++ {
				result = append(result, i) // добавляем в результирующий массив
			}
		} else {
			n, err := strconv.Atoi(r)
			if err != nil {
				return nil, fmt.Errorf("некорректное число: %q", r)
			}
			result = append(result, n)
		}
	}
	return result, nil
}

// Line обрабатывает одну строку по заданным флагам и возвращает результат
func Line(f flags.Flags, line string) (string, error) {
	if f.Separated && !strings.Contains(line, f.Delimiter) {
		return "", nil
	}
	if f.Fields != "" {
		return fieldsFlag(f, line)
	}
	return line, nil
}
