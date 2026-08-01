package main

import (
	"log"
	"os"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/handlers"
	"autoservice-crm/internal/middleware"

	_ "autoservice-crm/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           AutoService CRM API
// @version         1.0
// @description     RESTful API for AutoService CRM management system.
// @termsOfService  http://swagger.io/terms/

// @contact.name    API Support
// @contact.url     http://localhost:8080

// @license.name    MIT
// @license.url     https://opensource.org/licenses/MIT

// @host            localhost:8080
// @BasePath        /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	if err := database.ConnectDB(); err != nil {
		log.Fatalf("Critical DB Error: %v", err)
	}
	defer database.Pool.Close()

	router := gin.Default()

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Serve Swagger Documentation UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API Route Group /api
	api := router.Group("/api")
	{
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "pong"})
		})

		// Open auth route
		api.POST("/login", handlers.LoginHandler)

		// Protected routes
		auth := api.Group("/")
		auth.Use(middleware.AuthMiddleware())
		{
			// User management
			auth.GET("/users", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.GetUsersHandler)
			auth.POST("/users", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.RegisterUserHandler)
			auth.DELETE("/users/:id", middleware.RoleMiddleware("Керівник"), handlers.DeleteUserHandler)
			auth.GET("/roles", handlers.GetRolesHandler)
			auth.GET("/employees", handlers.GetEmployeesHandler)

			// Clients
			auth.GET("/clients", handlers.GetClientsHandler)
			auth.POST("/clients", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateClientHandler)
			auth.PUT("/clients/:id", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.UpdateClientHandler)

			// Dashboard & Audit
			auth.GET("/dashboard", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.GetDashboardHandler)
			auth.GET("/audit-logs", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.GetAuditLogsHandler)

			// Inventory & Services
			auth.GET("/inventory", handlers.GetInventoryHandler)
			auth.POST("/inventory/arrival", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.RegisterArrivalHandler)
			auth.GET("/services", handlers.GetServicesHandler)
			auth.POST("/services", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateServiceHandler)

			// Orders & Cars
			auth.GET("/orders", handlers.GetOrdersHandler)
			auth.POST("/orders", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateOrderHandler)
			auth.GET("/orders/:id", handlers.GetOrderByIdHandler)
			auth.PUT("/orders/:id", handlers.UpdateOrderHandler)
			auth.POST("/cars", handlers.CreateCarHandler)
			auth.GET("/cars/:id/history", handlers.GetCarHistoryHandler)

			// Payments
			auth.POST("/orders/:id/pay/cash", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.PayWithCash)
			auth.POST("/orders/:id/pay/stripe", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateStripeCheckout)
			auth.POST("/orders/:id/pay/verify-stripe", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.VerifyStripePayment)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on http://localhost:%s", port)
	log.Printf("Swagger documentation available at http://localhost:%s/swagger/index.html", port)
	router.Run(":" + port)
}
