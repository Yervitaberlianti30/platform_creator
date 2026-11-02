package controllers

import (
	"net/http"
	"platform-creator/backend/services"

	"github.com/gin-gonic/gin"
)

type InstagramController struct {
	Service *services.InstagramService
}

func NewInstagramController() *InstagramController {
	return &InstagramController{
		Service: services.NewInstagramService(),
	}
}

type InstagramRequest struct {
	ContentURL string `json:"content_url" form:"content_url"`
}

func (ic *InstagramController) ValidateLink(c *gin.Context) {
	var request InstagramRequest

	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "data tidak valid",
		})
		return
	}

	if err := ic.Service.ValidateContentURL(request.ContentURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Link Instagram valid",
		"platform": "Instagram",
		"content_url": request.ContentURL,
	})
}