package main

import (
	"fmt"
	"os"

	flag "github.com/spf13/pflag"

	"mycut/internal/cut"
	"mycut/internal/flags"
	"mycut/internal/reader"
)

func main() {

	f := flags.Parse()

	args := flag.Args() // всё, что не флаги

	var lines []string
	var err error

	if len(args) > 0 {
		filename := args[0]
		lines, err = reader.ReadLines(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения файла: %v\n", err)
		}
	} else {
		lines, err = reader.ReadStdin()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения stdin: %v\n", err)
		}
	}

	for _, line := range lines {
		res, err := cut.Line(f, line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
			continue
		}
		fmt.Println(res)
	}

}
