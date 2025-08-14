package main

import (
	"testtask/api"
	"testtask/db"

	_ "github.com/lib/pq"

	"github.com/gin-gonic/gin"
)

func main(){
	gin.SetMode(gin.ReleaseMode)
	
	db.InitDB()
	defer db.CloseDB()

	db.CreateTable()

	rout := gin.Default()
	rout.GET("/product/", api.GetProducts)
	rout.GET("/product/:id", api.GetProduct)
	rout.POST("/product/", api.AddProduct)
	rout.PUT("/product/:id", api.PutProduct)
	rout.DELETE("/product/:id", api.DeleteProduct)
	rout.GET("/measure/", api.GetMeasure)
	rout.GET("/measure/:id", api.GetInformation)
	rout.POST("/measure/", api.AddMesuree)
	rout.PUT("/measure/:id", api.PutMeasure)
	rout.DELETE("/measure/:id", api.DeleteMeasure)

	rout.Run(":8080")
}