package main

import (
	"book-api/config"
	"book-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {

	config.InitDB()

	r := gin.Default()

	routes.RegisterBooksRoute(r)

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
