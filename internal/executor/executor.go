package executor

import (
	"errors"
	"fmt"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/compiler"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/db"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/helpers"
	"github.com/duarteareiasdosreis/basic-sqlite/internal/schema"
)

type ExecuteResult int

const (
	ExecuteResultSuccess ExecuteResult = iota
	ExecuteResultTableFull
	ExecuteResultFailure
)

func ExecuteStatement(table *db.Table, stmt compiler.Statement) (ExecuteResult, error) {
	switch stmt.Type {
	case compiler.StatementTypeInsert:
		return executeInsertCommand(table, stmt.Row)

	case compiler.StatementTypeSelect:
		return executeSelectCommand(table)

	default:
		return ExecuteResultFailure, errors.New("unrecognized statement type")
	}
}

func executeInsertCommand(table *db.Table, row schema.ColumnSchema) (ExecuteResult, error) {
	//fmt.Println("Inserting row:\n%+v\n", row)

	if table.NumRows >= schema.TableMaxRows {
		return ExecuteResultTableFull, nil
	}

	rowSlot, err := schema.RowSlot(table, table.NumRows)
	if err != nil {
		return ExecuteResultFailure, err
	}

	serializedRow, err := schema.SerializeRow(row)
	if err != nil {
		return ExecuteResultFailure, err
	}

	fmt.Printf("Serialized row:\n%v\n", helpers.PrintMemoryDump(serializedRow))
	fmt.Printf("Row slot before copy:\n%v\n", helpers.PrintMemoryDump(rowSlot))
	copy(rowSlot, serializedRow)
	fmt.Printf("Row slot after copy:\n%v\n", helpers.PrintMemoryDump(rowSlot))
	table.NumRows++

	return ExecuteResultSuccess, nil
}

func executeSelectCommand(table *db.Table) (ExecuteResult, error) {

	for i := uint32(0); i < table.NumRows; i++ {
		rowSlot, err := schema.RowSlot(table, i)
		if err != nil {
			return ExecuteResultFailure, err
		}

		row, err := schema.DeserializeRow(rowSlot)
		if err != nil {
			return ExecuteResultFailure, err
		}

		// Print the row
		println(row.Id, string(row.Username[:]), string(row.Email[:]))
	}

	return ExecuteResultSuccess, nil
}
