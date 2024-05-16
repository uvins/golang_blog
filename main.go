package main

import (
	"NeuroToxic/routes"
	"database/sql"
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// pgsql connection data
const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "123123"
	dbname   = "toxic"
)

func main() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)

	r := gin.Default()

	r.Use(cors.Default()) // allow all proxies (unsafe)

	routes.SetupRoutes(r, db)

	fmt.Println("Listening on http://localhost:8080")

	err = r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")

	if err != nil {
		panic(err)
	}
}
