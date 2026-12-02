package tasks

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"dbms/structures"
)

func Run(number string, input *bufio.Reader, output io.Writer) error {
	switch number {
	case "1":
		return postfix(input, output)
	case "3":
		return genome(input, output)
	case "4":
		return stress(input, output)
	case "5":
		return recoverTree(input, output)
	case "6.1":
		return benchmark(output)
	case "6.2":
		return employees(input, output)
	case "7":
		return runCache(input, output)
	}
	return errors.New("unknown task: " + number)
}

func space(c byte) bool {
	return strings.ContainsRune(" \t\r\n\v\f", rune(c))
}

func operandChar(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' ||
		c >= '0' && c <= '9' || c == '_' || c >= 128
}

func precedence(op string) int {
	switch op {
	case "+", "-":
		return 1
	case "*", "/":
		return 2
	case "u+", "u-":
		return 3
	case "^":
		return 4
	}
	return 0
}

func emitTop(operators *structures.Stack, result *structures.Array) {
	top, _ := operators.Pop()
	result.Push(top)
}

func postfix(input *bufio.Reader, output io.Writer) error {
	expression, err := input.ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	var operators structures.Stack
	var result structures.Array
	expectOperand, compact := true, true

	for i := 0; i < len(expression); {
		c := expression[i]
		if space(c) {
			i++
			continue
		}
		if operandChar(c) {
			if !expectOperand {
				return errors.New("expected operator")
			}
			start, characters := i, 0
			for i < len(expression) && operandChar(expression[i]) {
				if expression[i]&0xC0 != 0x80 {
					characters++
				}
				i++
			}
			result.Push(expression[start:i])
			compact = compact && characters == 1
			expectOperand = false
			continue
		}
		i++
		if c == '(' && expectOperand {
			operators.Push("(")
			continue
		}
		if c == ')' && !expectOperand {
			for top, ok := operators.Peek(); ok && top != "("; top, ok = operators.Peek() {
				emitTop(&operators, &result)
			}
			if _, ok := operators.Pop(); !ok {
				return errors.New("unmatched ')'")
			}
			continue
		}
		op := string(c)
		if expectOperand && (c == '+' || c == '-') {
			operators.Push("u" + op)
			compact = false
			continue
		}
		if expectOperand || precedence(op) == 0 {
			return errors.New("invalid expression")
		}
		for top, ok := operators.Peek(); ok; top, ok = operators.Peek() {
			if precedence(top) < precedence(op) || precedence(top) == precedence(op) && c == '^' {
				break
			}
			emitTop(&operators, &result)
		}
		operators.Push(op)
		expectOperand = true
	}

	if expectOperand {
		return errors.New("expected operand")
	}
	for top, ok := operators.Peek(); ok; top, ok = operators.Peek() {
		if top == "(" {
			return errors.New("unmatched '('")
		}
		emitTop(&operators, &result)
	}
	separator := " "
	if compact {
		separator = ""
	}
	result.WriteTo(output, separator)
	fmt.Fprintln(output)
	return nil
}

func genome(input io.Reader, output io.Writer) error {
	var first, second string
	if _, err := fmt.Fscan(input, &first, &second); err != nil {
		return err
	}
	var pairs structures.StringSet
	for i := 1; i < len(second); i++ {
		pairs.Add(second[i-1 : i+1])
	}
	score := 0
	for i := 1; i < len(first); i++ {
		if pairs.Contains(first[i-1 : i+1]) {
			score++
		}
	}
	fmt.Fprintln(output, score)
	return nil
}

func stress(input io.Reader, output io.Writer) error {
	var count int
	if _, err := fmt.Fscan(input, &count); err != nil || count < 0 {
		return errors.New("invalid dictionary size")
	}
	var dictionary structures.Array
	for i := 0; i < count; i++ {
		var word string
		if _, err := fmt.Fscan(input, &word); err != nil {
			return err
		}
		dictionary.Push(strings.ToLower(word) + ":" + word)
	}
	dictionary.Sort()

	mistakes := 0
	for {
		var word string
		if _, err := fmt.Fscan(input, &word); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		accents := 0
		for _, letter := range word {
			if letter >= 'A' && letter <= 'Z' {
				accents++
			}
		}
		if accents != 1 {
			mistakes++
			continue
		}
		prefix := strings.ToLower(word) + ":"
		entry, _ := dictionary.Get(dictionary.LowerBound(prefix))
		if strings.HasPrefix(entry, prefix) {
			exact, _ := dictionary.Get(dictionary.LowerBound(prefix + word))
			if exact != prefix+word {
				mistakes++
			}
		}
	}
	fmt.Fprintln(output, mistakes)
	return nil
}
