package main

import (
	"fmt"
	"os"

	"archimedes-fb/internal/httpapi"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "archimedes-fb: "+err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return httpapi.ListenAndServe(":8080")
	}
	switch args[0] {
	case "buoy":
		path, err := httpapi.NeedOneFile("buoy", args[1:])
		if err != nil {
			return err
		}
		return httpapi.RunBuoyFile(path)
	case "draft":
		path, err := httpapi.NeedOneFile("draft", args[1:])
		if err != nil {
			return err
		}
		return httpapi.RunDraftFile(path)
	case "help", "-h", "--help":
		fmt.Fprint(os.Stdout, httpapi.Usage())
		return nil
	default:
		return fmt.Errorf("unknown command %q; use buoy, draft, or no arguments for HTTP on :8080", args[0])
	}
}
