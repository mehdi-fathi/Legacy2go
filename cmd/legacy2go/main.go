package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"legacy2go"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "scan":
		if err := scan(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "write":
		if err := write(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
}

func scan(args []string) error {
	root, err := onePath(args)
	if err != nil {
		return err
	}
	project, err := legacy2go.Scan(root)
	if err != nil {
		return err
	}
	fmt.Printf("%s\n", project.Name)
	fmt.Printf("routes %d\n", len(project.Routes))
	fmt.Printf("models %d\n", len(project.Models))
	fmt.Printf("migrations %d\n", len(project.Migrations))
	fmt.Printf("controllers %d\n", len(project.Controllers))
	fmt.Printf("form requests %d\n", len(project.FormRequests))
	fmt.Printf("jobs %d\n", len(project.Jobs))
	fmt.Printf("mailables %d\n", len(project.Mailables))
	fmt.Printf("events %d\n", len(project.Events))
	fmt.Printf("listeners %d\n", len(project.Listeners))
	fmt.Printf("middleware %d\n", len(project.Middleware))
	fmt.Printf("commands %d\n", len(project.Commands))
	fmt.Printf("policies %d\n", len(project.Policies))
	fmt.Printf("views %d\n", len(project.Views))
	fmt.Printf("seeders %d\n", len(project.Seeders))
	fmt.Printf("factories %d\n", len(project.Factories))
	fmt.Printf("notifications %d\n", len(project.Notifications))
	fmt.Printf("observers %d\n", len(project.Observers))
	fmt.Printf("enums %d\n", len(project.Enums))
	fmt.Printf("config files %d\n", len(project.Configs))
	fmt.Printf("env keys %d\n", len(project.EnvKeys))
	for _, warn := range project.Warnings {
		fmt.Printf("warning: %s\n", warn)
	}
	return nil
}

func write(args []string) error {
	path, rest := splitPath(args)
	fs := flag.NewFlagSet("write", flag.ContinueOnError)
	out := fs.String("o", "out", "directory for the plan and generated Go")
	module := fs.String("module", "app", "module path of the Laravel Go application")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if path == "" {
		var err error
		path, err = onePath(fs.Args())
		if err != nil {
			return err
		}
	} else if len(fs.Args()) > 0 {
		return fmt.Errorf("expected one Laravel application path")
	}
	root := path
	project, err := legacy2go.Scan(root)
	if err != nil {
		return err
	}
	if err := legacy2go.Write(*out, legacy2go.Build(project, *module)); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n", *out)
	return nil
}

func splitPath(args []string) (string, []string) {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	return "", args
}

func onePath(args []string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("expected one Laravel application path")
	}
	return args[0], nil
}

func usage() {
	fmt.Fprintf(os.Stderr, `legacy2go scans a Laravel PHP application and writes a Laravel Go skeleton.

Usage:
  legacy2go scan <laravel-path>
  legacy2go write <laravel-path> [-o dir] [-module app]

scan prints what it found. write creates MIGRATION.md, inventory.json, plan.json,
and generated Go under the output directory. The Go is a starting point for a
Laravel Go app created with laravel new. It does not translate method bodies.
`)
}
