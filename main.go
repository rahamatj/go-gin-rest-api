package main

import (
	"strconv"

	"rahamatj.xyz/db"
	"rahamatj.xyz/todos"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()

	router := gin.Default()

	router.GET("/todos", func(c *gin.Context) {
		todoList, err := todos.GetTodos()
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, todoList)
	})

	router.GET("/todos/:id", func(c *gin.Context) {
		id := c.Param("id")
		todo, err := todos.GetTodo(id)
		if err != nil {
			c.JSON(404, gin.H{"error": "Todo not found"})
			return
		}
		c.JSON(200, todo)
	})

	router.POST("/todos", func(c *gin.Context) {
		var todo todos.Todo
		if err := c.ShouldBind(&todo); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if todo.Title == "" {
			c.JSON(400, gin.H{"error": "title is required"})
			return
		}

		id, err := todo.Store()
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(201, gin.H{"id": id})
	})

	router.PUT("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid todo ID"})
			return
		}
		var todo todos.Todo
		if err := c.ShouldBind(&todo); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		todo.ID = id
		if err := todo.Update(); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": "Todo updated successfully"})
	})

	router.DELETE("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(400, gin.H{"error": "invalid todo ID"})
			return
		}
		todo := todos.Todo{ID: id}
		if err := todo.Delete(); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": "Todo deleted successfully"})
	})

	router.PATCH("/todos/toggle/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil {
			c.JSON(400, gin.H{"error": "invalid todo ID"})
			return
		}

		todo := todos.Todo{ID: id}
		if err := todo.ToggleCompleted(); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"id": id, "err": err})
	})

	router.Run() // listens on 0.0.0.0:8080 by default
}
