package main

import (
	"excelExporter/handler"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	_ "net/http"
)

const port = 8090

func main() {
	r := gin.Default()
	r.POST("/generate-excel", handler.GenerateExcel)

	log.Println("Server is running on port ", port)
	r.Run(fmt.Sprintf(":%d", port))
}
