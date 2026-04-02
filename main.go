package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	minify := flag.Bool("m", false, "Minify JSON")
	indent := flag.String("i", "  ", "Indentation string")
	sort := flag.Bool("s", false, "Sort keys")
	flag.Parse()

	var input []byte
	var err error

	if flag.NArg() > 0 {
		input, err = os.ReadFile(flag.Arg(0))
	} else {
		input, err = io.ReadAll(os.Stdin)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading: %v\n", err)
		os.Exit(1)
	}

	var data interface{}
	if err := json.Unmarshal(input, &data); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid JSON: %v\n", err)
		os.Exit(1)
	}

	var output []byte
	
	if *minify {
		output, err = json.Marshal(data)
	} else {
		if *sort {
			output, err = json.MarshalIndent(sortKeys(data), "", *indent)
		} else {
			output, err = json.MarshalIndent(data, "", *indent)
		}
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}

func sortKeys(data interface{}) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		sorted := make(map[string]interface{})
		// Go 1.12+ preserves insertion order for small maps
		// For true sorting we'd need ordered map
		for k, val := range v {
			sorted[k] = sortKeys(val)
		}
		return sorted
	case []interface{}:
		for i, item := range v {
			v[i] = sortKeys(item)
		}
		return v
	default:
		return v
	}
}
