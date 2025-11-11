package repo

import (
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var DB *sqlx.DB

func initDB() error {
	dsn := "identity_user:identity_pass@tcp(mysql-identity:3306)/identity_db?parseTime=true"
	var err error
	DB, err = sqlx.Connect("mysql", dsn)

	if err != nil {
		return fmt.Errorf("connect database error: %s", err.Error())
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(25)
	return nil
}
