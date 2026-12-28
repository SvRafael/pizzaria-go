package main

import (
	"encoding/json"
	"fmt"
	"os"
	"pizzaria/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

var pizzas []models.Pizza

func main() {
	//var nomePizzaria string = "Pizzaria Go"
	//nomePizzaria := "Pizzaria Go"
	//instagram, telefone := "@pizzaria_go", 11997464536
	loadPizzas()
	router := gin.Default()
	router.GET("/pizzas", getPizzas)
	router.POST("/pizzas", createPizzas)
	router.GET("/pizzas/:id", getPizzasById)
	router.DELETE("/pizzas/:id", deletePizzaById)
	router.PUT("/pizzas/:id", editarPizzaById)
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
	newPizza.ID = len(pizzas) + 1
	pizzas = append(pizzas, newPizza)
	savePizza()
	ctx.JSON(201, newPizza)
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

func loadPizzas() {
	file, err := os.Open("data/pizza.json")
	if err != nil {
		fmt.Println("Error file: ", err)
		return
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&pizzas); err != nil {
		fmt.Println("Error decoding JSON: ", err)
	}
}

func savePizza() {
	file, err := os.Create("data/pizza.json")
	if err != nil {
		fmt.Println("Error file: ", err)
		return
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(pizzas); err != nil {
		fmt.Println("Error encoding JSON: ", err)
	}
}

func deletePizzaById(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(400, gin.H{
			"erro": err.Error()})
		return
	}

	for i, p := range pizzas {
		if p.ID == id {
			pizzas = append(pizzas[:i], pizzas[i+1:]...)
			savePizza()
			ctx.JSON(200, gin.H{"message: ": "Pizza deleted"})
			return
		}
	}

	ctx.JSON(404, gin.H{"message": "Pizza not found"})
}

func editarPizzaById(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(400, gin.H{
			"erro": err.Error()})
		return
	}

	var updatedPizza models.Pizza
	if err := ctx.ShouldBindJSON(&updatedPizza); err != nil {
		ctx.JSON(400, gin.H{"erro": err.Error()})
		return
	}

	for i, p := range pizzas {
		if p.ID == id {
			pizzas[i] = updatedPizza
			pizzas[i].ID = id
			savePizza()
			ctx.JSON(200, pizzas[i])
			return
		}
	}

	ctx.JSON(404, gin.H{"message": "Pizza not found"})
}
