package interfaces

import (
	"net/http"
	"strconv"

	"github.com/Bin-hy/ue-server/internal/biz"
	"github.com/Bin-hy/ue-server/internal/service"
	"github.com/gin-gonic/gin"
)

func GetUserLocationsHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		locations, err := svc.GetOnlineUserLocations(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": locations})
	}
}

func GetUserBasicHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		basic, err := svc.GetUserBasic(c.Request.Context(), uint(id))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": basic})
	}
}

type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
	Altitude  float64 `json:"altitude"`
}

func UpdateUserLocationHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		var req UpdateLocationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := svc.UpdateLocation(c.Request.Context(), uint(id), req.Latitude, req.Longitude, req.Altitude); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "location updated"})
	}
}

// Admin Handlers

func ListUsersHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		pageStr := c.DefaultQuery("page", "1")
		pageSizeStr := c.DefaultQuery("page_size", "10")
		page, _ := strconv.Atoi(pageStr)
		pageSize, _ := strconv.Atoi(pageSizeStr)

		users, count, err := svc.ListUsers(c.Request.Context(), page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"data":  users,
			"total": count,
			"page":  page,
		})
	}
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
	SCode    string `json:"s_code"`
	Gender   string `json:"gender"`
	Age      uint8  `json:"age"`
}

func CreateUserHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		basic := &biz.UserBasic{
			Nickname: req.Nickname,
			SCode:    req.SCode,
			Gender:   req.Gender,
			Age:      req.Age,
		}

		// Validate/Normalize Gender
		if basic.Gender != "男" && basic.Gender != "女" && basic.Gender != "未知" {
			basic.Gender = "未知"
		}

		if err := svc.CreateUser(c.Request.Context(), req.Username, req.Password, basic); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "user created"})
	}
}

type UpdateUserRequest struct {
	Nickname string `json:"nickname"`
	SCode    string `json:"s_code"`
	Gender   string `json:"gender"`
	Age      uint8  `json:"age"`
}

func UpdateUserHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		var req UpdateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		basic := &biz.UserBasic{
			UserID:   uint(id),
			Nickname: req.Nickname,
			SCode:    req.SCode,
			Gender:   req.Gender,
			Age:      req.Age,
		}

		// Validate/Normalize Gender
		if basic.Gender != "男" && basic.Gender != "女" && basic.Gender != "未知" {
			basic.Gender = "未知"
		}

		if err := svc.UpdateUserBasic(c.Request.Context(), basic); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "user updated"})
	}
}

type UpdateUserStatusRequest struct {
	IsOnline bool `json:"is_online"`
}

func UpdateUserStatusHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		var req UpdateUserStatusRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := svc.UpdateUserStatus(c.Request.Context(), uint(id), req.IsOnline); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "status updated"})
	}
}

func DeleteUserHandler(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		if err := svc.DeleteUser(c.Request.Context(), uint(id)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "user deleted"})
	}
}
