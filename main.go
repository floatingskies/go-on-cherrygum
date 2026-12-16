package main

// cherrygum: command line entry point for Go on Cherrygum.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const cherrygumVersion = "1.0.0"

const usageText = `cherrygum %s: websites built with convention over configuration

Usage:
  cherrygum init <name> [--force]
  cherrygum generate page <name> [--force]
  cherrygum generate collection <name> [--force]
  cherrygum serve [-p PORT] [--base-url PATH]
  cherrygum build [--base-url PATH]
  cherrygum version
`

func printUsage() {
	fmt.Printf(usageText, cherrygumVersion)
}

func parseArgs(args []string, valueFlags []string) ([]string, map[string]string, map[string]bool, error) {
	positionals := []string{}
	values := map[string]string{}
	booleans := map[string]bool{}
	isValueFlag := func(flag string) bool {
		for _, name := range valueFlags {
			if name == flag {
				return true
			}
		}
		return false
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--") {
			name := arg
			value := ""
			hasValue := false
			if eq := strings.Index(arg, "="); eq != -1 {
				name = arg[:eq]
				value = arg[eq+1:]
				hasValue = true
			}
			if isValueFlag(name) {
				if !hasValue {
					if i+1 >= len(args) {
						return nil, nil, nil, fmt.Errorf("option `%s` needs a value", name)
					}
					i++
					value = args[i]
				}
				values[name] = value
			} else if name == "--force" || name == "--help" {
				booleans[name] = true
			} else {
				return nil, nil, nil, fmt.Errorf("unknown option `%s`", name)
			}
			continue
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			if arg == "-p" && isValueFlag("--port") {
				if i+1 >= len(args) {
					return nil, nil, nil, fmt.Errorf("option `-p` needs a value")
				}
				i++
				values["--port"] = args[i]
			} else if arg == "-h" {
				booleans["--help"] = true
			} else {
				return nil, nil, nil, fmt.Errorf("unknown option `%s`", arg)
			}
			continue
		}
		positionals = append(positionals, arg)
	}
	return positionals, values, booleans, nil
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return 1
	}
	command := args[0]
	if command == "--version" || command == "-v" || command == "version" {
		fmt.Printf("cherrygum %s\n", cherrygumVersion)
		return 0
	}
	if command == "--help" || command == "-h" || command == "help" {
		printUsage()
		return 0
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	switch command {
	case "init":
		positionals, _, flags, err := parseArgs(args[1:], nil)
		if err == nil && flags["--help"] {
			printUsage()
			return 0
		}
		if err == nil && len(positionals) != 1 {
			err = fmt.Errorf("usage: cherrygum init <name> [--force]")
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		name := positionals[0]
		files, err := initSite(cwd, name, flags["--force"])
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		fmt.Printf("Created site `%s` with %d files:\n", name, len(files))
		for _, path := range files {
			fmt.Printf("  %s/%s\n", name, path)
		}
		fmt.Println()
		fmt.Println("Next steps:")
		fmt.Printf("  cd %s\n", name)
		fmt.Println("  cherrygum serve       # http://127.0.0.1:4000")
		fmt.Println("  cherrygum build       # static site in dist/")
	case "generate", "g":
		positionals, _, flags, err := parseArgs(args[1:], nil)
		if err == nil && flags["--help"] {
			printUsage()
			return 0
		}
		if err == nil && len(positionals) != 2 {
			err = fmt.Errorf("usage: cherrygum generate page|collection <name> [--force]")
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		target, name := positionals[0], positionals[1]
		switch target {
		case "page":
			files, err := generatePage(cwd, name, flags["--force"])
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				return 1
			}
			fmt.Printf("Generated page `/%s`:\n", name)
			for _, path := range files {
				fmt.Printf("  %s\n", path)
			}
		case "collection":
			files, err := generateCollection(cwd, name, flags["--force"])
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				return 1
			}
			fmt.Printf("Generated collection `%s` (routes /%s and /%s/:slug):\n", name, name, name)
			for _, path := range files {
				fmt.Printf("  %s\n", path)
			}
		default:
			fmt.Fprintf(os.Stderr, "error: unknown generator `%s` (use page or collection)\n", target)
			return 1
		}
	case "serve":
		positionals, values, flags, err := parseArgs(args[1:], []string{"--port", "--base-url"})
		if err == nil && flags["--help"] {
			printUsage()
			return 0
		}
		if err == nil && len(positionals) > 0 {
			err = fmt.Errorf("serve does not take arguments")
		}
		port := 4000
		if err == nil {
			if raw, ok := values["--port"]; ok {
				parsed, parseErr := strconv.Atoi(raw)
				if parseErr != nil {
					err = fmt.Errorf("invalid port `%s`", raw)
				} else {
					port = parsed
				}
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		if err := serveSite(cwd, port, values["--base-url"]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
	case "build":
		positionals, values, flags, err := parseArgs(args[1:], []string{"--base-url"})
		if err == nil && flags["--help"] {
			printUsage()
			return 0
		}
		if err == nil && len(positionals) > 0 {
			err = fmt.Errorf("build does not take arguments")
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		site, err := loadSite(cwd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		report, err := site.build(values["--base-url"])
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 1
		}
		for _, warning := range report.Warnings {
			fmt.Fprintf(os.Stderr, "warning: %s\n", warning)
		}
		fmt.Printf("Built %d HTML pages into dist/ (base_url = %s)\n", report.Pages, report.BaseURL)
		for _, path := range report.Files {
			fmt.Printf("  dist/%s\n", filepath.ToSlash(path))
		}
		fmt.Println()
		fmt.Println("Upload `dist/` to any static host, or push to run CI.")
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command `%s`\n", command)
		printUsage()
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:]))
}
