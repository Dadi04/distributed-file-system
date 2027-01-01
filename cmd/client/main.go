package main

import (
	"fmt"
	"os"
	"projekat/internal/client"
)

func main() {
	err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: client <server_address> <command_name> [arguments...]")
	}

	c, err := client.New(args[0])
	if err != nil {
		return err
	}

	command := args[1]
	switch command {
	case "mkdir":
		if len(args) != 3 {
			return fmt.Errorf("usage: client <server_address> mkdir <path>")
		}
		return c.Mkdir(args[2])
	case "ls":
		if len(args) != 3 {
			return fmt.Errorf("usage: client <server_address> ls <path>")
		}
		rows, err := c.Ls(args[2])
		if err != nil {
			return err
		}
		for _, row := range rows {
			fmt.Println(row)
		}
		return nil
	case "rm":
		if len(args) != 3 {
			return fmt.Errorf("usage: client <server_address> rm <path>")
		}
		return c.Rm(args[2])
	case "mv":
		if len(args) != 4 {
			return fmt.Errorf("usage: client <server_address> mv <old_path> <new_path>")
		}
		return c.Mv(args[2], args[3])
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}
