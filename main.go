package main

import (
	"excelExporter/handler"
	"github.com/gin-gonic/gin"
	"log"
	_ "net/http"
)

func main() {
	r := gin.Default()
	r.POST("/generate-excel", handler.GenerateExcel)

	log.Println("Server is running on port 8080")
	r.Run(":8090")
}
