package main

import (
	"github.com/censys/scan-takehome/pkg/service"
)


func main() {
	db := service.DBConn{}
	db.ConnectDB()
	defer db.Close()
	service.ConsumePubsub(db)
}