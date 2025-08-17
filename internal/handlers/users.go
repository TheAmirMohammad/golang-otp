package handlers

import (
	"net/http"
	"strconv"

	"otp-service/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandlers struct{ db *gorm.DB }

func NewUserHandlers(db *gorm.DB) *UserHandlers { return &UserHandlers{db: db} }

// ListUsers godoc
// @Summary List users
// @Description Paginated users with optional search by phone
// @Tags Users
// @Produce json
// @Param page query int false "Page (default 1)"
// @Param page_size query int false "Page size (default 10)"
// @Param search query string false "Search by phone"
// @Success 200 {array} models.User
// @Security BearerAuth
// @Router /users [get]
func (h *UserHandlers) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	search := c.Query("search")

	q := h.db.Model(&models.User{})
	if search != "" {
		q = q.Where("phone LIKE ?", "%"+search+"%")
	}

	var users []models.User
	if err := q.Offset((page - 1) * size).Limit(size).Order("id DESC").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
		return
	}
	c.JSON(http.StatusOK, users)
}

// GetUser godoc
// @Summary Get user by ID
// @Tags Users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} models.User
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /users/{id} [get]
func (h *UserHandlers) GetUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}
