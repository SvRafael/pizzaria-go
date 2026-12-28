package main

import (
	"pizzaria/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

var pizzas = []models.Pizza{
	{ID: 1, Nome: "Toscana", Preco: 49.50},
	{ID: 2, Nome: "Marguerita", Preco: 79.50},
	{ID: 3, Nome: "Atum com queijo", Preco: 69.50},
}

func main() {
	//var nomePizzaria string = "Pizzaria Go"
	//nomePizzaria := "Pizzaria Go"
	//instagram, telefone := "@pizzaria_go", 11997464536

	router := gin.Default()
	router.GET("/pizzas", getPizzas)
	router.POST("/pizzas", createPizzas)
	router.GET("/pizzas/:id", getPizzasById)
	router.Run()
}

func getPizzas(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"pizzas": pizzas,
	})
}

func createPizzas(ctx *gin.Context) {
	var newPizza models.Pizza
	if err := ctx.ShouldBindJSON(&newPizza); err != nil {
		ctx.JSON(400, gin.H{
			"erro": err.Error(),
		})
		return
	}
	pizzas = append(pizzas, newPizza)
}

func getPizzasById(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(400, gin.H{
			"erro": err.Error(),
		})
		return
	}
	for _, p := range pizzas {
		if p.ID == id {
			ctx.JSON(200, p)
			return
		}
	}
	ctx.JSON(404, gin.H{"message": "Pizza not found"})
}
