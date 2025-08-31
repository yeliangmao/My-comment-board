package main

import (
	"Gin/api"
	"Gin/inits"

	"github.com/gin-gonic/gin"
)

func main() {
	inits.Init()
	r := gin.Default()
	api.Run(r)
	r.Run(":8080")
}
