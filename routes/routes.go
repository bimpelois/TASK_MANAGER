import package routes

import (
	"github.com/gin-gonic/gin"
	"TASK_MANAGER/handlers"
)

func SetupRouter(r *gin.Engine) {
	api:= r.Group("/api"/"v1")
	{
		task := api.Group("/tasks")
		{

			task.GET("/", handlers.GetTasks)
			task.POST("/", handlers.CreateTask)
			task.GET("/:id", handlers.GetTaskByID)
		}
	}
}