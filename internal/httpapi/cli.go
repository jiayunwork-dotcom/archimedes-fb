package httpapi

import (
	"encoding/json"
	"fmt"
	"os"

	"archimedes-fb/internal/hull"
)

func RunBuoyFile(path string) error {
	c, err := hull.LoadCase(path)
	if err != nil {
		return err
	}
	out, err := EvaluateBuoyCase(c)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func RunDraftFile(path string) error {
	c, err := hull.LoadCase(path)
	if err != nil {
		return err
	}
	out, err := EvaluateDraftCase(c)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func RunBuoyBytes(raw []byte) error {
	c, err := hull.ParseCase(raw)
	if err != nil {
		return err
	}
	out, err := EvaluateBuoyCase(c)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func RunDraftBytes(raw []byte) error {
	c, err := hull.ParseCase(raw)
	if err != nil {
		return err
	}
	out, err := EvaluateDraftCase(c)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func Usage() string {
	return stringsJoin(
		"archimedes-fb — Archimedes buoyancy and prism draft",
		"",
		"Usage:",
		"  archimedes-fb                 start HTTP on :8080",
		"  archimedes-fb buoy <file>     buoyancy from a JSON case",
		"  archimedes-fb draft <file>    prism draft from a JSON case",
		"",
	)
}

func stringsJoin(parts ...string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += "\n"
		}
		out += p
	}
	if out != "" && out[len(out)-1] != '\n' {
		out += "\n"
	}
	return out
}

func NeedOneFile(cmd string, args []string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("%s expects exactly one JSON file", cmd)
	}
	return args[0], nil
}
