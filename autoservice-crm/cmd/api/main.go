package main

import (
	"log"
	"os"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/gin-contrib/cors"
	"autoservice-crm/internal/middleware"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Попередження: файл .env не знайдено")
	}

	if err := database.ConnectDB(); err != nil {
		log.Fatalf("Критична помилка БД: %v", err)
	}
	defer database.Pool.Close()

	router := gin.Default()

	// Налаштування CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Налаштовуємо групу маршрутів /api
	api := router.Group("/api")
	{
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "pong"})
		})
		
		// Відкриті маршрути авторизації
		api.POST("/login", handlers.LoginHandler)

		// Захищені маршрути
		auth := api.Group("/")
		auth.Use(middleware.AuthMiddleware())
		{
			// Керування користувачами (Адмін та Менеджер)
			auth.GET("/users", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.GetUsersHandler)
			auth.POST("/users", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.RegisterUserHandler)
			auth.DELETE("/users/:id", middleware.RoleMiddleware("Керівник"), handlers.DeleteUserHandler)
			auth.GET("/roles", handlers.GetRolesHandler)
			auth.GET("/employees", handlers.GetEmployeesHandler)

			// Клієнти
			auth.GET("/clients", handlers.GetClientsHandler)
			auth.POST("/clients", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateClientHandler)
			auth.PUT("/clients/:id", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.UpdateClientHandler)

			// Дашборд та аудит
			auth.GET("/dashboard", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.GetDashboardHandler)
			auth.GET("/audit-logs", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.GetAuditLogsHandler)

			// Склад та послуги
			auth.GET("/inventory", handlers.GetInventoryHandler)
			auth.POST("/inventory/arrival", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.RegisterArrivalHandler)
			auth.GET("/services", handlers.GetServicesHandler)
			auth.POST("/services", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateServiceHandler)

			// Замовлення та авто
			auth.GET("/orders", handlers.GetOrdersHandler)
			auth.POST("/orders", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateOrderHandler)
			auth.GET("/orders/:id", handlers.GetOrderByIdHandler)
			auth.PUT("/orders/:id", handlers.UpdateOrderHandler) // Механік теж може оновлювати статус або додавати послуги
			auth.POST("/cars", handlers.CreateCarHandler)
			auth.GET("/cars/:id/history", handlers.GetCarHistoryHandler)

			// Оплати
			auth.POST("/orders/:id/pay/cash", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.PayWithCash)
			auth.POST("/orders/:id/pay/stripe", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.CreateStripeCheckout)
			auth.POST("/orders/:id/pay/verify-stripe", middleware.RoleMiddleware("Керівник", "Менеджер"), handlers.VerifyStripePayment)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Сервер запущено на http://localhost:%s", port)
	router.Run(":" + port)
}
