package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"gear/internal/embedder"
	"gear/operations"
)

// App coordinates menu-driven operations for save/circuit management.
type App struct {
	reader   InputReader
	transfer *embedder.CircuitTransfer
}

func (a *App) Run() error {
	for {
		clearScreen()
		fmt.Println("Geareo Save Tool")
		printMenu()

		choice, err := a.promptInt("Select an option")
		if err != nil {
			return err
		}

		switch choice {
		case 1:
			err = operations.RunListCircuits()
		case 2:
			err = operations.RunRemoveCircuit(a.reader)
		case 3:
			err = operations.RunCopyCircuit(a.reader, a.transfer)
		case 4:
			err = operations.RunMoveCircuit(a.reader, a.transfer)
		case 5:
			err = operations.RunExportCircuit(a.reader, a.transfer)
		case 6:
			err = operations.RunImportCircuit(a.reader, a.transfer)
		case 7:
			err = operations.RunFormatSave()
		case 8:
			err = a.RunAutoBuilderMenu()
		case 9:
			err = operations.RunRestoreBackup(a.reader)

		case 0:
			fmt.Println("Goodbye.")
			return nil
		default:
			fmt.Println("Invalid option.")
			continue
		}

		if err != nil {
			fmt.Printf("Operation failed: %v\n", err)
		} else {
			fmt.Println("Operation completed.")
		}
	}
}

func (a *App) RunAutoBuilderMenu() error {
	for {
		clearScreen()
		fmt.Println("Auto Builders")
		printAutoBuildersMenu()

		choice, err := a.promptInt("Select an option")
		if err != nil {
			return err
		}

		switch choice {
		case 1:
			err = operations.RunBuildRom(a.reader)

		case 2:
			err = operations.RunBuildDisplay(a.reader)

		case 3:
			err = operations.RunBuildInnerDisplay(a.reader)

		case 0:
			return nil
		default:
			fmt.Println("Invalid option.")
			continue
		}

		if err != nil {
			fmt.Printf("Operation failed: %v\n", err)
		} else {
			fmt.Println("Operation completed.")
		}
	}
}

func clearScreen() {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		// Windows expects cmd.exe to run the built-in 'cls' command
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		// Unix, Linux, and macOS use the 'clear' binary directly
		cmd = exec.Command("clear")
	}

	// Redirect command output to the standard terminal output
	cmd.Stdout = os.Stdout
	cmd.Run()
}
