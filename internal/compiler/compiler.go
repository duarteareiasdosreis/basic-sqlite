package compiler

import (
	"fmt"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/schema"
	"strings"
)

type StatementType int

const (
	StatementTypeSelect StatementType = iota
	StatementTypeInsert
)

type Statement struct {
	Type StatementType
	Row  schema.ColumnSchema
}

type CompileError struct {
	Message string
}

func (e *CompileError) Error() string {
	return e.Message
}

func Compile(source string) (Statement, error) {
	var stmt Statement

	words := strings.Fields(source)
	if len(words) == 0 {
		return stmt, &CompileError{Message: "Empty command"}
	}

	switch words[0] {
	case "select":
		stmt.Type = StatementTypeSelect
	case "insert":
		if len(words) != 4 {
			return stmt, &CompileError{Message: "Syntax error. Expected: insert <id> <username> <email>"}
		}

		// Parse ID
		_, err := fmt.Sscanf(words[1], "%d", &stmt.Row.Id)
		if err != nil {
			return stmt, &CompileError{Message: "Invalid ID format"}
		}

		// Parse Username
		username := words[2]
		if len(username) > len(stmt.Row.Username) {
			return stmt, &CompileError{Message: "Username too long"}
		}
		copy(stmt.Row.Username[:], username)

		// Parse Email
		email := words[3]
		if len(email) > len(stmt.Row.Email) {
			return stmt, &CompileError{Message: "Email too long"}
		}
		copy(stmt.Row.Email[:], email)
		stmt.Type = StatementTypeInsert
	default:
		return stmt, &CompileError{Message: "Unrecognized command"}
	}

	//fmt.Printf("Compiled statement: %+v\n", stmt)
	return stmt, nil
}
