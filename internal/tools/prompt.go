package tools

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func IsInteractiveTerminal(stream *os.File) bool {
	if stream == nil {
		return false
	}
	info, err := stream.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func PromptYesNo(out io.Writer, in io.Reader, question string) (bool, error) {
	_, _ = fmt.Fprintf(out, "%s [y/N]: ", question)
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	answer := strings.TrimSpace(strings.ToLower(line))
	return answer == "y" || answer == "yes" || answer == "j" || answer == "ja", nil
}
