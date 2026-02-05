package handlers

import (
	"net/http"

	"notificator/dto"
	"notificator/services"

	"github.com/gin-gonic/gin"
)

func (h Handler) Message(c *gin.Context) {
	service := services.NewService(&h.broker)
	dto := dto.MessageDto{}
	err := c.BindJSON(&dto)
	if err != nil {
		errorResponse(c, err.Error(), nil)
		return
	}
	err = service.Send(dto)
	if err != nil {
		errorResponse(c, err.Error(), nil)
		return
	}
	c.JSON(http.StatusOK, "Success send message to broker")
}

func errorResponse(c *gin.Context, message string, status *int) {
	defaultStatus := http.StatusBadRequest
	if status == nil {
		status = &defaultStatus
	}
	c.JSON(*status, gin.H{"error": message})
}
