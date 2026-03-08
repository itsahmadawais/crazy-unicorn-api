package controllers

import (
	"net/http"
	"strconv"
	"unicorn-api/models"
	"unicorn-api/storage"

	"github.com/gin-gonic/gin"
)

func CreateUnicorn(c *gin.Context) {
	var newUnicorn models.Unicorn
	if err := c.BindJSON(&newUnicorn); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newUnicorn.ID = storage.NextID
	storage.NextID++
	storage.Unicorns = append(storage.Unicorns, newUnicorn)
	c.JSON(http.StatusCreated, newUnicorn)
}

func GetAllUnicorns(c *gin.Context) {
	c.JSON(http.StatusOK, storage.Unicorns)
}

func GetUnicorn(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	for _, u := range storage.Unicorns {
		if u.ID == id {
			c.JSON(http.StatusOK, u)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Unicorn not found"})
}

func UpdateUnicorn(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var updated models.Unicorn
	if err := c.BindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i, u := range storage.Unicorns {
		if u.ID == id {
			storage.Unicorns[i].Name = updated.Name
			storage.Unicorns[i].Color = updated.Color
			c.JSON(http.StatusOK, storage.Unicorns[i])
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Unicorn not found"})
}

func DeleteUnicorn(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	for i, u := range storage.Unicorns {
		if u.ID == id {
			storage.Unicorns = append(storage.Unicorns[:i], storage.Unicorns[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Unicorn deleted"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Unicorn not found"})
}
