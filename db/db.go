package db

import (
	"database/sql"
	"log"
)

var DB *sql.DB

func InitDB(){
	conn:= "user=1 password=1 dbname=db host=localhost port=5432 sslmode=disable"
	var err error
	DB, err = sql.Open("postgres", conn)
	if err != nil{
		log.Fatal(err)
	}
	err = DB.Ping()
	if err != nil{
		log.Fatal(err)
	}
	log.Println("БД подключен")
}

func CreateTable(){
	query :=`
	CREATE TABLE IF NOT EXISTS measures(
		id SERIAL PRIMARY KEY,
		name VARCHAR(50) NOT NULL
	)
	`
	_, err := DB.Exec(query)
	if err!= nil{
		log.Fatal(err)
	}
	
	
	
	query = `
	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name VARCHAR(50) NOT NULL,
		quantity INT NOT NULL,
		unit_coast FLOAT NOT NULL,
		measure_id INTEGER REFERENCES measures(id) ON DELETE SET NULL 
	)
	`
	_, err = DB.Exec(query)
	if err!= nil{
		log.Fatal(err)
	}
	

}

func CloseDB(){
	DB.Close()
}