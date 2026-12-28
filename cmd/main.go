package main

import (
	"pizzaria/internal/data"
	"pizzaria/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	data.LoadPizzas()
	router := gin.Default()
	router.GET("/pizzas", handler.GetPizzas)
	router.POST("/pizzas", handler.CreatePizzas)
	router.GET("/pizzas/:id", handler.GetPizzasById)
	router.DELETE("/pizzas/:id", handler.DeletePizzaById)
	router.PUT("/pizzas/:id", handler.EditarPizzaById)
	router.POST("/pizzas/:id/reviews", handler.PostReview)
	router.Run()
}
