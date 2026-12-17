package talplate

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// ignored returns the lines of a .gitignore; none if there is no file.
func ignored(path string) ([]string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), nil
}

// ignore adds the missing lines to a .gitignore and keeps what is in it.
func ignore(path string, lines ...string) error {
	have, err := ignored(path)
	if err != nil {
		return err
	}
	var add []string
	for _, l := range lines {
		if !slices.Contains(have, l) {
			add = append(add, l)
		}
	}
	if len(add) == 0 {
		return nil
	}
	text := strings.Join(add, "\n") + "\n"
	if len(have) > 0 && have[len(have)-1] != "" {
		text = "\n" + text
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644) //nolint:gosec // G302: a .gitignore is not secret; CI and other users read the checkout
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(f, text)
	return errors.Join(err, f.Close())
}
