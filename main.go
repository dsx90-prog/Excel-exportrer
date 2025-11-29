package main

import (
	"excelExporter/handler"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
)

const port = 8090

func main() {
	r := gin.Default()

	// Initialize handler with dependencies
	excelHandler := handler.NewExcelHandler()

	// Register routes
	r.POST("/generate-excel", excelHandler.GenerateExcel)

	// Add health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	log.Printf("Server is running on port %d\n", port)
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
