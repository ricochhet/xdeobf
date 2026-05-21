package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
)

var (
	name        = "xdeobf"
	buildDate   string
	gitHash     string
	buildOn     string
	versionFlag bool
)

func version() {
	fmt.Printf("%s-%s\n", "xdeobf", gitHash)
	fmt.Printf("Build date: %s\n", buildDate)
	fmt.Printf("Build on: %s\n", buildOn)
	os.Exit(0)
}

func usage() {
	fmt.Println("Run without -h or -version flags to start.")
	flag.PrintDefaults()
}

func main() {
	flag.BoolVar(&versionFlag, "version", false, "show version")
	flag.BoolVar(&versionFlag, "v", false, "show version")

	flag.Usage = usage

	flag.Parse()

	if versionFlag {
		version()
	}

	if err := commands(); err != nil {
		log.Fatalf("failed to run command: %v\n", err)
	}
}

func commands() error {
	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		return errors.New("no arguments provided")
	}

	input, err := os.Open(args[1])
	if err != nil {
		return err
	}
	defer input.Close()

	output, err := os.Create(args[2])
	if err != nil {
		return err
	}
	defer output.Close()

	mode := args[0]
	format := args[3]

	switch mode {
	case "obfuscate", "obf", "o":
		return obfuscate(input, output, format)
	case "deobfuscate", "deobf", "d":
		return deobfuscate(input, output, format)
	default:
		return fmt.Errorf("unknown mode: %s", mode)
	}
}
