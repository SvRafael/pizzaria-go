package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type Pizza struct {
	ID    int
	nome  string
	preco float64
}

func main() {
	//var nomePizzaria string = "Pizzaria Go"
	//nomePizzaria := "Pizzaria Go"
	//instagram, telefone := "@pizzaria_go", 11997464536
	var pizzas = []Pizza{
		{ID: 1, nome: "Toscana", preco: 49.50},
		{ID: 2, nome: "Marguerita", preco: 79.50},
		{ID: 3, nome: "Atum com queijo", preco: 69.50},
	}
	fmt.Println(pizzas)

	router := gin.Default()
	router.GET("/pizzas", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"pizzas": "Toscana, Calabresa",
		})
	})
	router.Run()
}
