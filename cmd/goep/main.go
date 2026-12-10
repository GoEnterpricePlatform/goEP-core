package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/GoEnterpricePlatform/goEP-core/internal/cli"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "goep:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return interactive()
	}

	switch args[0] {
	case "create-module":
		return cli.CreateModule(args[1:])
	case "module":
		if len(args) > 1 {
			switch args[1] {
			case "activate", "deactivate":
				return cli.ManageModule(args[1:])
			case "install", "uninstall":
				return cli.ManageModuleInstall(args[1:])
			case "delete":
				return cli.DeleteModule(args[2:])
			}
		}
		if len(args) == 2 {
			return cli.CreateModule(args[1:])
		}
		usage()
		return fmt.Errorf("usage: go run ./cmd/goep module <create-name|activate|deactivate|install|uninstall|delete>")
	case "schema", "assemble-schema":
		if len(args) != 1 {
			return errors.New("schema does not accept arguments")
		}
		return cli.AssembleSchema()
	case "generate-module-registry":
		return cli.GenerateModuleRegistry(args[1:])
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func interactive() error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("goEP Core")
	fmt.Println("What would you like to do?")
	fmt.Println("  1) Create a module")
	fmt.Println("  2) Assemble the PostgreSQL schema")
	fmt.Println("  3) Regenerate the module registries")
	fmt.Println("  4) Toggle a module active or inactive")
	fmt.Println("  5) Toggle a module's PostgreSQL migrations in Lite (install behavior in lite)")
	fmt.Println("  6) Delete a module")
	fmt.Println("  q) Quit")
	fmt.Print("Select an option: ")

	choice, err := readLine(reader)
	if err != nil {
		return err
	}
	switch choice {
	case "1":
		fmt.Print("Module name (e.g. sales-reports): ")
		name, err := readLine(reader)
		if err != nil {
			return err
		}
		if name == "" {
			return errors.New("module name cannot be empty")
		}
		fmt.Print("Description (optional): ")
		summary, err := readLine(reader)
		if err != nil {
			return err
		}
		args := []string{}
		if summary != "" {
			args = append(args, "--summary", summary)
		}
		return cli.CreateModule(append(args, name))
	case "2":
		return cli.AssembleSchema()
	case "3":
		return cli.GenerateModuleRegistry(nil)
	case "4":
		return cli.ManageModule(nil)
	case "5":
		return cli.ManageModuleInstall(nil)
	case "6":
		return cli.DeleteModule(nil)
	case "q", "Q":
		return nil
	default:
		return fmt.Errorf("invalid option: %q", choice)
	}
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func usage() {
	fmt.Println(`Usage:
  go run ./cmd/goep                         Open the interactive menu
  go run ./cmd/goep create-module <name>    Create a module
  go run ./cmd/goep module activate <name>  Activate a module
  go run ./cmd/goep module deactivate <name> Deactivate a module
  go run ./cmd/goep module install <name> Include PostgreSQL migrations in Lite
  go run ./cmd/goep module uninstall <name> Exclude PostgreSQL migrations from Lite
  go run ./cmd/goep module delete <name>    Delete a module (asks for confirmation)
  go run ./cmd/goep module delete --yes <name> Delete a module without prompting
  go run ./cmd/goep schema                  Assemble schema.sql
  go run ./cmd/goep generate-module-registry [options]

With no arguments, the CLI asks which action to perform.`)
}
