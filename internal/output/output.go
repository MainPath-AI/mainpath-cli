package output

import (
	"fmt"
	"os"
)

func Info(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ℹ️ "+format+"\n", args...)
}

func OK(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "✅ "+format+"\n", args...)
}

func Warn(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "⚠️ "+format+"\n", args...)
}

func Error(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "❌ "+format+"\n", args...)
}

func Die(code int, format string, args ...any) {
	Error(format, args...)
	os.Exit(code)
}
