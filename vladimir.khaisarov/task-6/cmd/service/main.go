package main

import (
	"database/sql"
	"flag"
	"log"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/xayse/task-6/internal/db"
	mywifi "github.com/xayse/task-6/internal/wifi"
)

func main() {
	driver := flag.String("driver", "postgres", "sql driver name")
	dsn := flag.String("dsn", "", "database connection string")

	flag.Parse()

	if *dsn != "" {
		runDB(*driver, *dsn)
	}

	runWiFi()
}

func runDB(driver, dsn string) {
	sqlDB, err := sql.Open(driver, dsn)
	if err != nil {
		log.Printf("open db: %v", err)

		return
	}
	defer sqlDB.Close()

	service := db.New(sqlDB)

	names, err := service.GetNames()
	if err != nil {
		log.Printf("get names: %v", err)

		return
	}

	log.Printf("names: %v", names)

	uniqueNames, err := service.GetUniqueNames()
	if err != nil {
		log.Printf("get unique names: %v", err)

		return
	}

	log.Printf("unique names: %v", uniqueNames)
}

func runWiFi() {
	client, err := mdwifi.New()
	if err != nil {
		log.Printf("create wifi client: %v", err)

		return
	}
	defer client.Close()

	service := mywifi.New(client)

	names, err := service.GetNames()
	if err != nil {
		log.Printf("get wifi names: %v", err)

		return
	}

	log.Printf("wifi names: %v", names)

	addrs, err := service.GetAddresses()
	if err != nil {
		log.Printf("get wifi addresses: %v", err)

		return
	}

	log.Printf("wifi addresses: %v", addrs)
}
