package main

import (
	"fmt"
	"movie-server/router"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	router.RegisterRoute(server)

	err := server.Run(":8080")

	if err != nil {
		fmt.Println("fail to start server")
		panic(err)
	}
	fmt.Println("listening at port 8080")

}
