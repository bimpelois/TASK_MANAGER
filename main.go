package main

import (
	"github.com/gin-gonic/gin"
	:"TASK_MANAGER/routes"
)

func main() {
	r:= gin.Default()
	routes.UserRoute(r)	
	r.Run(":8080") 
}

