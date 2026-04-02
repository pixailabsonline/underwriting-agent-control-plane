package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"controltower/classifier"
)

func main() {
	inputPath := flag.String("input", "", "Path to input JSON scenario")
	outputPath := flag.String("output", "", "Optional path to write classification output JSON")
	flag.Parse()

	if *inputPath == "" {
		fmt.Fprintln(os.Stderr, "missing required flag: -input")
		os.Exit(1)
	}

	inputBytes, err := os.ReadFile(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input error: %v\n", err)
		os.Exit(1)
	}

	var in classifier.Input
	if err := json.Unmarshal(inputBytes, &in); err != nil {
		fmt.Fprintf(os.Stderr, "json parse error: %v\n", err)
		os.Exit(1)
	}

	result := classifier.Classify(in)
	outBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "json marshal error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(outBytes))

	if *outputPath != "" {
		if err := os.WriteFile(*outputPath, outBytes, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write output error: %v\n", err)
			os.Exit(1)
		}
	}
}
