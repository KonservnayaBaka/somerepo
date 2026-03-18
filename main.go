package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// Line represents a single line of text with its line number.
type Line struct {
	Num  int
	Text string
}

func printLine(filename string, multi, numbers bool, num int, text string) {
	if multi {
		fmt.Print(filename + ":")
	}
	if numbers {
		fmt.Printf("%d:", num)
	}
	fmt.Println(text)
}

func process(r io.Reader, filename string, matcher func(string) bool, count, numbers, invert bool, before, after int, multi bool) {
	if count {
		lineNum := 0
		selectedCount := 0
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			lineNum++
			match := matcher(scanner.Text())
			selected := match
			if invert {
				selected = !selected
			}
			if selected {
				selectedCount++
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		if multi {
			fmt.Printf("%s:%d\n", filename, selectedCount)
		} else {
			fmt.Printf("%d\n", selectedCount)
		}
		return
	}

	var (
		lineNum     int = 0
		lastPrinted int = -1
		inAfter     int = 0
		buffer      []Line
	)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		lineNum++
		text := scanner.Text()
		match := matcher(text)
		selected := match
		if invert {
			selected = !selected
		}
		printThis := false
		if inAfter > 0 {
			printThis = true
			if selected {
				inAfter = after
			} else {
				inAfter--
			}
		} else if selected {
			for _, ln := range buffer {
				if ln.Num > lastPrinted {
					printLine(filename, multi, numbers, ln.Num, ln.Text)
					lastPrinted = ln.Num
				}
			}
			printThis = true
			inAfter = after
		}
		if printThis {
			printLine(filename, multi, numbers, lineNum, text)
			lastPrinted = lineNum
		}
		buffer = append(buffer, Line{Num: lineNum, Text: text})
		if len(buffer) > before {
			buffer = buffer[1:]
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func main() {
	A := flag.Int("A", 0, "")
	B := flag.Int("B", 0, "")
	C := flag.Int("C", 0, "")
	c := flag.Bool("c", false, "")
	i := flag.Bool("i", false, "")
	v := flag.Bool("v", false, "")
	F := flag.Bool("F", false, "")
	n := flag.Bool("n", false, "")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: grep [options] pattern [file...]")
		os.Exit(1)
	}

	pattern := flag.Arg(0)
	files := flag.Args()[1:]

	var matcher func(string) bool
	if *F {
		pat := pattern
		if *i {
			pat = strings.ToLower(pat)
			matcher = func(s string) bool {
				return strings.Contains(strings.ToLower(s), pat)
			}
		} else {
			matcher = func(s string) bool {
				return strings.Contains(s, pattern)
			}
		}
	} else {
		reStr := pattern
		if *i {
			reStr = "(?i)" + reStr
		}
		re, err := regexp.Compile(reStr)
		if err != nil {
			fmt.Fprintln(os.Stderr, "grep: invalid regular expression: "+err.Error())
			os.Exit(1)
		}
		matcher = func(s string) bool {
			return re.MatchString(s)
		}
	}

	before := *B
	after := *A
	if *C > 0 {
		before = *C
		after = *C
	}

	multi := len(files) > 1

	if len(files) == 0 {
		process(os.Stdin, "", matcher, *c, *n, *v, before, after, false)
	} else {
		for _, file := range files {
			f, err := os.Open(file)
			if err != nil {
				fmt.Fprintln(os.Stderr, "grep: "+file+": "+err.Error())
				continue
			}
			process(f, file, matcher, *c, *n, *v, before, after, multi)
			f.Close()
		}
	}
}
