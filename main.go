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

// RequestData структура запроса
//type RequestData struct {
//	Headers []string   `json:"headers"`
//	Rows    [][]string `json:"rows"`
//}
//
//func generateExcel(c *gin.Context) {
//	var req RequestData
//	if err := c.ShouldBindJSON(&req); err != nil {
//		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
//		return
//	}
//
//	f := excelize.NewFile()
//	sheet := "Sheet1"
//	f.SetSheetName("Sheet1", sheet)
//
//	// Заполняем заголовки
//	for col, header := range req.Headers {
//		cell := fmt.Sprintf("%c1", 'A'+col)
//		f.SetCellValue(sheet, cell, header)
//	}
//
//	// Заполняем строки
//	for rowIdx, row := range req.Rows {
//		for colIdx, value := range row {
//			cell := fmt.Sprintf("%c%d", 'A'+colIdx, rowIdx+2)
//			f.SetCellValue(sheet, cell, value)
//		}
//	}
//
//	// Генерация имени файла
//	fileName := fmt.Sprintf("report_%d.xlsx", time.Now().Unix())
//
//	// Отправка файла пользователю
//	c.Header("Content-Disposition", "attachment; filename="+fileName)
//	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
//	c.Header("Content-Transfer-Encoding", "binary")
//
//	if err := f.Write(c.Writer); err != nil {
//		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create file"})
//	}
//}
//
//func main() {
//	r := gin.Default()
//	r.POST("/generate-excel", generateExcel)
//
//	r.Run(":8080")
//}
