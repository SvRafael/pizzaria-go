package main

import (
	"github.com/gin-gonic/gin"
)

type Pizza struct {
	ID    int     `json:"id"`
	Nome  string  `json:"nome"`
	Preco float64 `json:"preco"`
}

func main() {
	//var nomePizzaria string = "Pizzaria Go"
	//nomePizzaria := "Pizzaria Go"
	//instagram, telefone := "@pizzaria_go", 11997464536

	router := gin.Default()
	router.GET("/pizzas", getPizzas)
	router.Run()
}

func getPizzas(ctx *gin.Context) {
	var pizzas = []Pizza{
		{ID: 1, Nome: "Toscana", Preco: 49.50},
		{ID: 2, Nome: "Marguerita", Preco: 79.50},
		{ID: 3, Nome: "Atum com queijo", Preco: 69.50},
	}

	ctx.JSON(200, gin.H{
		"pizzas": pizzas,
	})
}
