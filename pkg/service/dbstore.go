package service

import (
	"fmt"
	"os"
	"database/sql"

	_ "github.com/lib/pq"
)


var  host     = "postgres_db"
var  port     = 5432
var  user     = os.Getenv("POSTGRES_USER")
var  password = os.Getenv("POSTGRES_PASSWORD")
var  dbname   = os.Getenv("POSTGRES_DB")


type DBConn struct {
	conn *sql.DB
}

func (db *DBConn) Close() {
   db.conn.Close()
}

func (db *DBConn) ConnectDB() {
	var err error
	connStr := os.Getenv("PSQL_URL")

	// Check if the environment variable was set
	if connStr == "" {
		connStr = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	}
	db.conn, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}

	err = db.conn.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Successfully connected to DB")
}

func (db *DBConn) InsertScan(ip string, port uint32, service string, ts int64, data_version int, data string) (int, error) {
	sqlStatement := `
	INSERT into scans (ip, port, service, ts, data_version, data) 
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id`

	id := 0
	err := db.conn.QueryRow(sqlStatement, ip, port, service, ts, data_version, data).Scan(&id)
	if err != nil {
		return id, err
	}

	fmt.Println("New scan inserted with ID:", id)
	return id, nil
}

func (db *DBConn) UpdateScan(id int, ts int64, data_version int, data string) (int64, error) {
	sqlStatement := `
	UPDATE scans 
	SET ts = $2, data_version = $3, data = $4
	WHERE id = $1`
	res, err := db.conn.Exec(sqlStatement, id, ts, data_version, data)
	if err != nil {
		panic(err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		panic(err)
	}
	fmt.Println("Number of rows updated: ", count)
	return count, nil
}

func (db *DBConn) QueryScan(ip string, port uint32, service string) (int, int64, error) {
	sqlStatement := `SELECT id, ts FROM scans WHERE ip = $1 and port = $2 and service = $3;`

	id := 0
	var ts int64
	row := db.conn.QueryRow(sqlStatement, ip, port, service)
	switch err := row.Scan(&id); err {
	case sql.ErrNoRows:
		fmt.Println("No rows returned")
		return id, ts, nil
	case nil:
		fmt.Println("found the record with id and timestamp: ", id, ts)
		return id, ts, nil
	default:
		panic(err)
	}
	
}