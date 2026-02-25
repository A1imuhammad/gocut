package flags

import (
	flag "github.com/spf13/pflag"
)

// Flags - структура для хранения флагов
type Flags struct {
	Fields    string // -f "1,3-5"
	Delimiter string // -d ";"
	Separated bool   // -s
}

// Parse - функция для парсинга флагов
func Parse() Flags {
	var f Flags
	flag.StringVarP(&f.Fields, "fields", "f", "", "номера полей для вывода (например: 1,3-5)")
	flag.StringVarP(&f.Delimiter, "delimiter", "d", "\t", "символ-разделитель (по умолчанию табуляция)")
	flag.BoolVarP(&f.Separated, "separated", "s", false, "показывать только строки, содержащие разделитель")

	flag.Parse()
	return f
}
