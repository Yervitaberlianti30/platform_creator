package controllers

import (
	"net/http"
	"platform-creator/backend/services"

	"github.com/gin-gonic/gin"
)

type TikTokController struct {
	Service *services.TikTokService
}

func NewTikTokController() *TikTokController {
	return &TikTokController{
		Service: services.NewTikTokService(),
	}
}

type TikTokRequest struct {
	ContentURL string `json:"content_url" form:"content_url"`
}

func (tc *TikTokController) ValidateLink(c *gin.Context) {
	var request TikTokRequest

	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "data tidak valid",
		})
		return
	}

	if err := tc.Service.ValidateContentURL(request.ContentURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Link TikTok valid",
		"platform": "TikTok",
		"content_url": request.ContentURL,
	})
}