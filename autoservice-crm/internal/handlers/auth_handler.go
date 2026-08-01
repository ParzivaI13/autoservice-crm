package handlers

import (
	"net/http"
	"strconv"
	"time"

	"autoservice-crm/internal/config"
	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// LoginHandler godoc
// @Summary      Authenticate user
// @Description  Accepts user credentials and returns a JWT access token along with the user role.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body models.LoginRequest true "Login Credentials"
// @Success      200 {object} map[string]string "Returns token and role"
// @Failure      400 {object} map[string]string "Invalid request"
// @Failure      401 {object} map[string]string "Invalid credentials"
// @Failure      403 {object} map[string]string "Account deactivated"
// @Router       /login [post]
func LoginHandler(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	user, err := repository.GetUserByLogin(req.Login)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid login or password"})
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid login or password"})
		return
	}

	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account deactivated. Contact your administrator."})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":       user.ID,
		"login":     user.Login,
		"role_name": user.RoleName,
		"role_id":   user.RoleID,
		"exp":       time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(config.JWTSecret())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString, "role": user.RoleName})
}

// RegisterUserHandler godoc
// @Summary      Register user
// @Description  Creates a new user account (Admin or Manager required).
// @Tags         Users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.RegisterRequest true "User Registration Details"
// @Success      201 {object} map[string]string "User created"
// @Failure      400 {object} map[string]string "Invalid request or role"
// @Failure      401 {object} map[string]string "Unauthorized"
// @Failure      403 {object} map[string]string "Forbidden role action"
// @Router       /users [post]
func RegisterUserHandler(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	callerRole, exists := c.Get("role_name")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	targetRoleName, err := repository.GetRoleByID(req.RoleID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role ID"})
		return
	}

	if (req.EmployeeID == nil || *req.EmployeeID == 0) && req.EmployeeName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Employee selection or new name is required"})
		return
	}

	var empID int
	if req.EmployeeID != nil && *req.EmployeeID > 0 {
		empID = *req.EmployeeID
	} else {
		position := "Employee"
		switch targetRoleName {
		case "Механік":
			position = "Механік"
		case "Менеджер":
			position = "Менеджер"
		case "Керівник":
			position = "Керівник"
		}

		newID, err := repository.CreateEmployee(req.EmployeeName, position)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create employee"})
			return
		}
		empID = newID
		req.EmployeeID = &empID
	}

	if callerRole == "Керівник" {
		// Admin can create any user
	} else if callerRole == "Менеджер" {
		if targetRoleName != "Механік" && targetRoleName != "Менеджер" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Managers can only create Manager or Mechanic accounts"})
			return
		}
	} else {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to create users"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	if err = repository.CreateUser(&req, string(hash)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
}

// GetUsersHandler godoc
// @Summary      List users
// @Description  Returns paginated list of system user accounts.
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        page   query int    false "Page number" default(1)
// @Param        size   query int    false "Page size"   default(20)
// @Param        search query string false "Search query by login"
// @Success      200 {object} models.PaginatedResponse
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /users [get]
func GetUsersHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	resp, err := repository.GetUsersPaginated(page, size, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetRolesHandler godoc
// @Summary      List roles
// @Description  Returns all available user roles.
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {array} models.Role
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /roles [get]
func GetRolesHandler(c *gin.Context) {
	roles, err := repository.GetAllRoles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch roles"})
		return
	}
	c.JSON(http.StatusOK, roles)
}

// DeleteUserHandler godoc
// @Summary      Delete user
// @Description  Soft-deletes a user account (Admin only).
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "User ID"
// @Success      200 {object} map[string]string "User deleted"
// @Failure      400 {object} map[string]string "Invalid ID"
// @Failure      403 {object} map[string]string "Forbidden"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /users/{id} [delete]
func DeleteUserHandler(c *gin.Context) {
	callerRole, exists := c.Get("role_name")
	if !exists || callerRole != "Керівник" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only Admin can delete users"})
		return
	}

	idStr := c.Param("id")
	userId, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if err = repository.DeleteUser(userId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}
