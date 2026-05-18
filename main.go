package main

import (
	"database/sql"
	"fmt"
	"os/exec"
	"github.com/gin-gonic/gin"
)

var db *sql.DB

func getUser(c *gin.Context) {
	name := c.Query("name")
	query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", name)
	rows, _ := db.Query(query)
	defer rows.Close()
	c.JSON(200, gin.H{"query": query})
}

func runHealth(c *gin.Context) {
	target := c.Query("host")
	out, _ := exec.Command("ping", "-c", "1", target).Output()
	c.String(200, string(out))
}

func main() {
	r := gin.Default()
	r.GET("/user", getUser)
	r.GET("/health", runHealth)
	r.Run(":8080")
}
