package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "demo":
		res, _ := compute(demoInput())
		enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"input": demoInput(), "result": res})
	case "--version", "version":
		fmt.Println("ara1640 1.0.0")
	case "analyze":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: analyze <file.json>"); os.Exit(2) }
		data, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in Input
		if err := json.Unmarshal(data, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		res, err := compute(in)
		if err != nil { fmt.Println(`{"error":"` + err.Error() + `"}`); os.Exit(1) }
		enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"input": in, "result": res})
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		} else { fmt.Print(graficoSVG()) }
	case "serve":
		if err := serve(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default:
		fmt.Fprintln(os.Stderr, "usage: demo | analyze <file.json> | grafico [path] | serve | --version")
		os.Exit(2)
	}
}
