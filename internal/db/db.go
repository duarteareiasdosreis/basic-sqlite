package db

type Page struct {
	Data []byte
}

const MaxPages = 100
const PageSize = 4096

type Table struct {
	NumRows uint32
	Pages   [MaxPages]*Page
}
