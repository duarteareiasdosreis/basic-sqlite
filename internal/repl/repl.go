package repl

import (
	"bufio"
	"fmt"
	"os"

	"github.com/duarteareiasdosreis/basic-sqlite/internal/compiler"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/db"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/executor"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/schema"
)

type ReplCommandStatus int

const (
	ReplCommandStatusSuccess ReplCommandStatus = iota
	ReplCommandStatusFailed
	ReplCommandStatusUnrecognized
)

func StartRepl() {
	globalTable := schema.InitTable()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("basic-sqlite > ")
		text, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Error reading input: %v\n", err)
			return
		}

		text = text[:len(text)-1] // Remove the newline character
		if text == "" {
			continue
		}

		// Meta-commands start with a dot (.)
		// Currently, we only handle .exit as a meta-command
		if text[0] == '.' {
			status, err := handleReplMetaCommand(text)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			fmt.Printf("Meta-command status: %v\n", status)
			continue
		}

		status, err := handleReplCommand(text, globalTable)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		fmt.Printf("Command status: %v\n", status)
	}
}

func handleReplCommand(text string, globalTable *db.Table) (ReplCommandStatus, error) {
	stmt, err := compiler.Compile(text)
	if err != nil {
		return ReplCommandStatusFailed, err
	}

	executorResult, err := executor.ExecuteStatement(globalTable, stmt)
	if err != nil {
		return ReplCommandStatusFailed, err
	}
	if executorResult == executor.ExecuteResultTableFull {
		return ReplCommandStatusFailed, fmt.Errorf("table full")
	}
	if executorResult == executor.ExecuteResultSuccess {
		return ReplCommandStatusSuccess, nil
	}
	return ReplCommandStatusFailed, fmt.Errorf("command handling failed")

}

func handleReplMetaCommand(text string) (ReplCommandStatus, error) {
	switch text {
	case ".exit":
		fmt.Println("Exiting REPL...")
		os.Exit(0)
	default:
		fmt.Printf("Unrecognized meta-command: %s\n", text)
	}
	// Placeholder for handling meta-commands (commands starting with '.')
	return ReplCommandStatusUnrecognized, nil
}
