package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	cmd := "demo"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1528 1.0.0")
	case "demo":
		out, _ := compute(demoInput())
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
	case "checklist":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: ara1528 checklist <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		out, err := compute(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
	case "grafico":
		if len(os.Args) > 2 {
			if err := os.WriteFile(os.Args[2], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		fmt.Printf("ARA 1528 http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | checklist <file.json> | grafico [file] | serve | --version")
		os.Exit(2)
	}
}
