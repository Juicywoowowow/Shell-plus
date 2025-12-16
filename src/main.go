package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	version = "1.0.0"
)

func main() {
	// CLI flags
	outputFile := flag.String("o", "", "Output file (default: input file with .sh extension)")
	checkOnly := flag.Bool("check", false, "Type-check only, do not generate output")
	verbose := flag.Bool("v", false, "Verbose output")
	showVersion := flag.Bool("version", false, "Show version")
	showHelp := flag.Bool("h", false, "Show help")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Shell++ Transpiler v%s\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage: spp [options] <input.spp>\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  spp hello.spp              # Transpile to hello.sh\n")
		fmt.Fprintf(os.Stderr, "  spp -o out.sh hello.spp    # Transpile to out.sh\n")
		fmt.Fprintf(os.Stderr, "  spp --check hello.spp      # Type-check only\n")
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("spp v%s\n", version)
		os.Exit(0)
	}

	if *showHelp || flag.NArg() < 1 {
		flag.Usage()
		os.Exit(0)
	}

	inputFile := flag.Arg(0)

	// Validate input file
	if !strings.HasSuffix(inputFile, ".spp") {
		fmt.Fprintf(os.Stderr, "Error: Input file must have .spp extension\n")
		os.Exit(1)
	}

	// Read input file
	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %s\n", err)
		os.Exit(1)
	}

	if *verbose {
		fmt.Printf("Compiling %s...\n", inputFile)
	}

	// Lexer
	lexer := NewLexer(string(content))

	// Parser
	parser := NewParser(lexer)
	program := parser.ParseProgram()

	if len(parser.Errors()) > 0 {
		fmt.Fprintf(os.Stderr, "Parse errors:\n")
		for _, err := range parser.Errors() {
			fmt.Fprintf(os.Stderr, "  %s\n", err)
		}
		os.Exit(1)
	}

	if *verbose {
		fmt.Printf("Parsed %d statements\n", len(program.Statements))
	}

	// Type checker
	typeChecker := NewTypeChecker()
	typeChecker.Check(program)

	if len(typeChecker.Errors()) > 0 {
		fmt.Fprintf(os.Stderr, "Type errors:\n")
		for _, err := range typeChecker.Errors() {
			fmt.Fprintf(os.Stderr, "  %s\n", err)
		}
		os.Exit(1)
	}

	if *verbose {
		fmt.Println("Type checking passed")
	}

	if *checkOnly {
		fmt.Println("✓ No errors found")
		os.Exit(0)
	}

	// Code generation
	codegen := NewCodeGenerator()
	output := codegen.Generate(program)

	// Determine output file
	outFile := *outputFile
	if outFile == "" {
		base := strings.TrimSuffix(inputFile, ".spp")
		outFile = base + ".sh"
	}

	// Create output directory if needed
	outDir := filepath.Dir(outFile)
	if outDir != "." && outDir != "" {
		os.MkdirAll(outDir, 0755)
	}

	// Write output
	err = os.WriteFile(outFile, []byte(output), 0755)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %s\n", err)
		os.Exit(1)
	}

	if *verbose {
		fmt.Printf("Generated %s\n", outFile)
	} else {
		fmt.Printf("✓ %s -> %s\n", inputFile, outFile)
	}
}
