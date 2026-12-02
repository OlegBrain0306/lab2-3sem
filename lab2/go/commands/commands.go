package commands

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"dbms/structures"
)

func ExecuteQuery(fileName, query string) (string, error) {
	fields := strings.Fields(query)
	if len(fields) != 2 {
		return "", errors.New("expected a command and one value")
	}
	command, value := fields[0], fields[1]
	if command != "SETADD" && command != "SETDEL" && command != "SET_AT" {
		return "", fmt.Errorf("unknown command: %s", command)
	}

	var set structures.StringSet
	content, err := os.ReadFile(fileName)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, entry := range strings.Fields(string(content)) {
		set.Add(entry)
	}

	switch command {
	case "SET_AT":
		return strconv.FormatBool(set.Contains(value)), nil
	case "SETADD":
		if !set.Add(value) {
			return "false", nil
		}
	case "SETDEL":
		if !set.Remove(value) {
			return "false", nil
		}
	}
	if err := writeSet(fileName, &set); err != nil {
		return "", err
	}
	return "true", nil
}

func writeSet(fileName string, set *structures.StringSet) error {
	file, err := os.CreateTemp(filepath.Dir(fileName), ".set-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	writer := bufio.NewWriter(file)
	set.ForEach(func(entry string) {
		fmt.Fprintln(writer, entry)
	})
	err = writer.Flush()
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), fileName)
}
