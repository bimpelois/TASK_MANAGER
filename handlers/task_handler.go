package handlers

import (
	"net/http"
	"strcony"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"TASK_MANAGER/models"
)

var(
	task []models.task
	nextID unit = 1
	mu sync.Mutex
)

func GetTasks(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK,gin.H{"data":task})
}

func CreateTask(c *gin.Context) {
	var input models.CreateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	mu.Lock()
	defer mu.Unlock()

	newTask := models.Task{
		ID:          strcony.Itoa(nextID),
		Title:       input.Title,
		Description: input.Description,
		Status:      models.StatusPending,
		CreatedAt:   time.Now(),
	}
	task = append(task, newTask)
	nextID++
	c.JSON(http.StatusCreated, gin.H{"data": newTask})
}

mu.Lock()
defer mu.Unlock()

for_, t := range task {
	if t.ID == unit("id") {
		c.JSON(http.StatusOK, gin.H{"data": t})
		return
	}
}
c.JSON(http.StatusNotFound,gin.H{"error":"Task not found"})


