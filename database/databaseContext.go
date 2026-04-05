package database

import (
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"
)

func OpenDatabase() *sql.DB {
	db, err := sql.Open("sqlserver", "server=localhost;user id=sa;password=Guilherme123@;port=1433;database=financial")

	if err != nil {
		fmt.Println(err.Error())
		panic("Nao foi possível conectar ao banco.")
	}

	return db
}

func CloseDatabase(db *sql.DB) {
	err := db.Close()
	if err != nil {
		fmt.Printf("Erro ao fechar a conexao com o banco.\n%s", err.Error())
		return
	}
}
