package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/mattn/go-isatty"
)

type SelectOption struct {
	Label       string
	Description string
	Value       string
}

func Select(prompt string, options []SelectOption, defaultIndex int) (int, error) {
	if len(options) == 0 {
		return -1, errors.New("no options provided")
	}
	if defaultIndex < 0 || defaultIndex >= len(options) {
		defaultIndex = 0
	}

	inFd := os.Stdin.Fd()
	outFd := os.Stdout.Fd()
	isInteractive := (isatty.IsTerminal(inFd) || isatty.IsCygwinTerminal(inFd)) &&
		(isatty.IsTerminal(outFd) || isatty.IsCygwinTerminal(outFd))

	if !isInteractive {
		return fallbackSelect(prompt, options, defaultIndex)
	}

	oldState, err := term.MakeRaw(inFd)
	if err != nil {
		return fallbackSelect(prompt, options, defaultIndex)
	}
	defer func() {
		_ = term.Restore(inFd, oldState)
		fmt.Print("\x1b[?25h")
	}()

	fmt.Print("\x1b[?25l")

	selectedIndex := defaultIndex
	numLines := len(options) + 1

	render := func(initial bool) {
		if !initial {
			fmt.Printf("\x1b[%dA\r", numLines)
		}

		fmt.Printf("\x1b[2K%s %s\r\n", Primary("?"), Bold(prompt))

		for i, opt := range options {
			var line string
			if i == selectedIndex {
				pointer := Primary("❯")
				label := Highlight(opt.Label)
				if opt.Description != "" {
					line = fmt.Sprintf("  %s %s  %s", pointer, label, Subtle(opt.Description))
				} else {
					line = fmt.Sprintf("  %s %s", pointer, label)
				}
			} else {
				pointer := " "
				label := opt.Label
				if opt.Description != "" {
					line = fmt.Sprintf("  %s %s  %s", pointer, label, Subtle(opt.Description))
				} else {
					line = fmt.Sprintf("  %s %s", pointer, label)
				}
			}
			fmt.Printf("\x1b[2K%s\r\n", line)
		}
	}

	finish := func() {
		fmt.Printf("\x1b[%dA\r", numLines)
		fmt.Printf("\x1b[2K%s %s %s\r\n", SuccessIcon.String(), Bold(prompt), Highlight(options[selectedIndex].Label))
		for i := 0; i < len(options); i++ {
			fmt.Print("\x1b[2K\r\n")
		}
		fmt.Printf("\x1b[%dA\r", len(options))
	}

	render(true)

	buf := make([]byte, 32)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return selectedIndex, err
		}
		if n == 0 {
			continue
		}

		switch {
		case buf[0] == 0x03:
			fmt.Print("\r\n")
			return -1, errors.New("canceled")

		case buf[0] == 0x04:
			finish()
			return selectedIndex, nil

		case buf[0] == '\r' || buf[0] == '\n' || buf[0] == ' ':
			finish()
			return selectedIndex, nil

		case buf[0] == 'k' || buf[0] == 'K':
			if selectedIndex > 0 {
				selectedIndex--
				render(false)
			}

		case buf[0] == 'j' || buf[0] == 'J':
			if selectedIndex < len(options)-1 {
				selectedIndex++
				render(false)
			}

		case buf[0] >= '1' && int(buf[0]-'1') < len(options):
			selectedIndex = int(buf[0] - '1')
			finish()
			return selectedIndex, nil

		case buf[0] == 0x1b:
			if n >= 3 && (buf[1] == '[' || buf[1] == 'O') {
				switch buf[2] {
				case 'A':
					if selectedIndex > 0 {
						selectedIndex--
						render(false)
					}
				case 'B':
					if selectedIndex < len(options)-1 {
						selectedIndex++
						render(false)
					}
				}
			}

		default:
			matched := false
			for i, opt := range options {
				if len(opt.Value) > 0 && strings.EqualFold(string(buf[0]), string(opt.Value[0])) {
					selectedIndex = i
					matched = true
					break
				}
			}
			if matched {
				finish()
				return selectedIndex, nil
			}
		}
	}
}

func fallbackSelect(prompt string, options []SelectOption, defaultIndex int) (int, error) {
	var choices []string
	for i, opt := range options {
		valKey := ""
		if len(opt.Value) > 0 {
			valKey = string(opt.Value[0])
		} else {
			valKey = fmt.Sprintf("%d", i+1)
		}
		keyDisplay := strings.ToLower(valKey)
		if i == defaultIndex {
			keyDisplay = strings.ToUpper(valKey)
		}
		if len(opt.Label) > 0 && strings.HasPrefix(strings.ToLower(opt.Label), strings.ToLower(valKey)) {
			choices = append(choices, fmt.Sprintf("[%s]%s", keyDisplay, opt.Label[len(valKey):]))
		} else {
			choices = append(choices, fmt.Sprintf("[%s] %s", keyDisplay, opt.Label))
		}
	}

	defaultKey := "1"
	if len(options[defaultIndex].Value) > 0 {
		defaultKey = string(options[defaultIndex].Value[0])
	}

	fmt.Printf("%s %s ", Bold(prompt), Subtle(fmt.Sprintf("%s (default: %s):", strings.Join(choices, "/"), defaultKey)))

	var line []byte
	b := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(b)
		if n == 1 {
			if b[0] == '\n' {
				break
			}
			line = append(line, b[0])
		}
		if err == io.EOF || err != nil {
			break
		}
	}

	if fd := os.Stdin.Fd(); !isatty.IsTerminal(fd) && !isatty.IsCygwinTerminal(fd) {
		fmt.Println()
	}

	ans := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(string(line), "\xef\xbb\xbf")))
	if ans == "" {
		return defaultIndex, nil
	}

	for i, opt := range options {
		if ans == fmt.Sprintf("%d", i+1) || strings.EqualFold(ans, opt.Value) || strings.EqualFold(ans, opt.Label) {
			return i, nil
		}
		if len(opt.Value) > 0 && strings.EqualFold(ans, string(opt.Value[0])) {
			return i, nil
		}
	}

	return defaultIndex, nil
}

