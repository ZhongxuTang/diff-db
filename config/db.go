package config

import (
	"database/sql"
	"log"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type DB struct {
	DbName string
	Db     *sql.DB
}

var DBArray []DB

func InitMysql(dataSourceName string) {
	db, err := sql.Open("mysql", dataSourceName)
	if err != nil {
		log.Panic("connect db failed", err)
	}
	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	var dbName string
	err = db.QueryRow("select database()").Scan(&dbName)
	if err == nil {
		log.Printf("connect db [ %s ] success", dbName)
		dbObj := DB{DbName: dbName, Db: db}
		DBArray = append(DBArray, dbObj)
	}
}

func GetDB(dbname string) (DB, bool) {
	for _, item := range DBArray {
		if strings.ToLower(item.DbName) == strings.ToLower(dbname) {
			return item, true
		}
	}
	return DB{}, false
}
