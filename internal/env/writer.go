package env

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

const dotEnvFile = ".env"

func Write(vars map[string]string) error {
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(vars[k])
		sb.WriteString("\n")
	}

	if err := os.WriteFile(dotEnvFile, []byte(sb.String()), 0o600); err != nil {
		return fmt.Errorf("could not write .env file: %w", err)
	}
	return nil
}
