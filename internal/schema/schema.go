package schema

import "github.com/duarteareiasdosreis/basic-sqlite/internal/db"

type TableSchema struct {
	Name    string
	Columns []ColumnSchema
}

type ColumnSchema struct {
	Id       uint32
	Username [32]byte
	Email    [255]byte
}

const RowSize = 4 + 32 + 255 // Id (4 bytes) + Username (32 bytes) + Email (255 bytes)
const RowsPerPage = db.PageSize / RowSize
const TableMaxRows = RowsPerPage * db.MaxPages

func SerializeRow(row ColumnSchema) ([]byte, error) {
	var serialized []byte
	// First 4 bytes for Id
	serialized = append(serialized,
		byte(row.Id>>24),
		byte(row.Id>>16),
		byte(row.Id>>8),
		byte(row.Id),
	)
	// Next 32 bytes for Username
	serialized = append(serialized, row.Username[:]...)
	// Next 255 bytes for Email
	serialized = append(serialized, row.Email[:]...)

	return serialized, nil
}

func DeserializeRow(data []byte) (ColumnSchema, error) {
	var row ColumnSchema
	row.Id = uint32(data[0])<<24 | uint32(data[1])<<16 | uint32(data[2])<<8 | uint32(data[3])
	copy(row.Username[:], data[4:36])
	copy(row.Email[:], data[36:291])
	return row, nil
}

func RowSlot(table *db.Table, rowNum uint32) ([]byte, error) {
	pageNum := rowNum / RowsPerPage
	if table.Pages[pageNum] == nil {
		table.Pages[pageNum] = &db.Page{Data: make([]byte, db.PageSize)}
	}
	page := table.Pages[pageNum]

	// Calculate the byte offset within the page
	rowOffset := rowNum % RowsPerPage
	// Each row takes RowSize bytes
	byteOffset := rowOffset * RowSize
	return page.Data[byteOffset : byteOffset+RowSize], nil
}

func InitTable() *db.Table {
	return &db.Table{
		NumRows: 0,
		Pages:   [db.MaxPages]*db.Page{},
	}
}
