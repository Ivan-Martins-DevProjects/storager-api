package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/config"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/database"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/database/seeds"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/email"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/handler"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/handler/middleware"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

func main() {
	// Permite rodar localmente com `go run` lendo o .env da raiz ou do
	// diretório do backend. Variáveis já exportadas têm prioridade.
	config.LoadDotEnv(".env", "../.env")

	router := gin.Default()
	// Limite razoável para uma SPA: 1 requisição por segundo sustentada,
	// com pico (burst) de até 60 requisições instantâneas por IP.
	limiter := middleware.NewRateLimiter(rate.Every(time.Second), 60)
	// Recuperação de senha dispara e-mail e precisa de um limite mais rígido.
	recoveryLimiter := middleware.NewRateLimiter(rate.Every(10*time.Second), 5)
	router.Use(limiter.Middleware(), middleware.ErrorHandler())

	db, _ := database.ConnectDB()
	if err := seeds.Run(db); err != nil {
		fmt.Printf("Erro ao realizar seeds: %v", err)
	}

	hashSecret := os.Getenv("HASH_SECRET")
	if hashSecret == "" {
		// Compatibilidade com o nome antigo usado nos arquivos .env.
		hashSecret = os.Getenv("JWT_SECRET")
	}
	if hashSecret == "" {
		log.Fatal("HASH_SECRET não configurado. Copie .env.example para .env e defina uma chave.")
	}

	// Auth Resources
	userRepository := repository.NewUserRepository(db)
	tutorialRepository := repository.NewTutorialRepository(db)
	roleRepository := repository.NewRoleRepository(db)
	organizationRepository := repository.NewOrganizationRepository(db)
	roleGroupRepo := repository.NewRoleGroupRepository(db)
	passwordResetRepository := repository.NewPasswordResetRepository(db)
	emailVerificationRepository := repository.NewEmailVerificationRepository(db)
	messageRepository := repository.NewMessageRepository(db)
	emailSender := email.NewBrevoSender(
		os.Getenv("BREVO_API_KEY"),
		os.Getenv("BREVO_SENDER_EMAIL"),
		os.Getenv("BREVO_SENDER_NAME"),
	)
	authService := service.NewAuthService(
		userRepository,
		tutorialRepository,
		roleRepository,
		organizationRepository,
		roleGroupRepo,
		passwordResetRepository,
		emailVerificationRepository,
		messageRepository,
		emailSender,
		os.Getenv("FRONTEND_URL"),
		hashSecret,
	)
	authHandler := handler.NewAuthHandler(authService)

	roleMiddleware := middleware.NewRoleHandler([]byte(hashSecret), roleRepository)

	// User Admin Resources
	userAdminService := service.NewUserAdminService(userRepository, roleRepository, roleGroupRepo, tutorialRepository)
	userAdminHandler := handler.NewUserAdminHandler(userAdminService)

	organizationService := service.NewOrganizationService(organizationRepository, userRepository)
	organizationHandler := handler.NewOrganizationHandler(organizationService)

	// Stock Resources
	stockRepo := repository.NewStockRepository(db)
	stockService := service.NewStockService(stockRepo)
	stockHandler := handler.NewStockHandler(stockService)

	//Stock-Product Resources
	stockProductRepo := repository.NewStockProductRepository(db)
	stockProductService := service.NewStockProductService(stockProductRepo)
	stockProductHandler := handler.NewStockProductHandler(stockProductService)

	// Category Resources
	categoryRepo := repository.NewCategoryRepository(db)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	// Counting Resources
	notificationPreferenceRepository := repository.NewNotificationPreferenceRepository(db)
	notificationService := service.NewNotificationService(
		notificationPreferenceRepository,
		userRepository,
		organizationRepository,
		messageRepository,
		emailSender,
	)
	notificationHandler := handler.NewNotificationHandler(notificationService)

	countingRepo := repository.NewCountingRepository(db)
	countingService := service.NewCountingService(countingRepo, userRepository, notificationService)
	countingHandler := handler.NewCountingHandler(countingService)

	// Dashboard Resources
	dashboardRepo := repository.NewDashboardRepository(db)
	dashboardService := service.NewDashboardService(dashboardRepo)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	v1 := router.Group("/api/v1")
	{
		authorization := v1.Group("/auth")
		{
			authorization.POST("/login", authHandler.Login)
			authorization.POST("/register", authHandler.CreateUser)
			authorization.POST("/logout", authHandler.Logout)
			authorization.GET("/me", authHandler.Me)
			authorization.PATCH("/tutorials/:id/complete", authHandler.CompleteTutorial)
			authorization.POST("/forgot-password", recoveryLimiter.Middleware(), authHandler.ForgotPassword)
			authorization.POST("/reset-password", recoveryLimiter.Middleware(), authHandler.ResetPassword)
			authorization.POST("/verify-email", recoveryLimiter.Middleware(), authHandler.VerifyEmail)
			authorization.POST("/resend-verification", recoveryLimiter.Middleware(), authHandler.ResendVerification)
		}

		users := v1.Group("/users")
		usersRead := users.Group("")
		usersRead.Use(roleMiddleware.Handle("user-read"))
		{
			usersRead.GET("/list-all-items", userAdminHandler.List)
			usersRead.GET("/permissions", userAdminHandler.Permissions)
		}
		usersCreate := users.Group("")
		usersCreate.Use(roleMiddleware.Handle("user-create"))
		{
			usersCreate.POST("/create", userAdminHandler.Create)
		}
		usersUpdate := users.Group("")
		usersUpdate.Use(roleMiddleware.Handle("user-update"))
		{
			usersUpdate.PUT("/:id", userAdminHandler.Update)
			usersUpdate.PATCH("/:id/tutorials/reset", userAdminHandler.ResetTutorials)
		}
		usersDelete := users.Group("")
		usersDelete.Use(roleMiddleware.Handle("user-delete"))
		{
			usersDelete.DELETE("/:id", userAdminHandler.Delete)
		}

		roleGroups := v1.Group("/role-groups")
		roleGroupsRead := roleGroups.Group("")
		roleGroupsRead.Use(roleMiddleware.Handle("role-group-read"))
		{
			roleGroupsRead.GET("/list-all", userAdminHandler.ListGroups)
		}
		roleGroupsCreate := roleGroups.Group("")
		roleGroupsCreate.Use(roleMiddleware.Handle("role-group-create"))
		{
			roleGroupsCreate.POST("/create", userAdminHandler.CreateGroup)
		}
		roleGroupsUpdate := roleGroups.Group("")
		roleGroupsUpdate.Use(roleMiddleware.Handle("role-group-update"))
		{
			roleGroupsUpdate.PUT("/:id", userAdminHandler.UpdateGroup)
		}
		roleGroupsDelete := roleGroups.Group("")
		roleGroupsDelete.Use(roleMiddleware.Handle("role-group-delete"))
		{
			roleGroupsDelete.DELETE("/:id", userAdminHandler.DeleteGroup)
		}

		organization := v1.Group("/organization")
		organization.Use(roleMiddleware.Handle("admin"))
		{
			organization.GET("", organizationHandler.Get)
			organization.PUT("", organizationHandler.Update)
			organization.DELETE("", organizationHandler.Delete)
		}

		dashboard := v1.Group("")
		dashboard.Use(roleMiddleware.Handle("dashboard-read"))
		{
			dashboard.GET("/dashboard", dashboardHandler.Get)
		}

		stock := v1.Group("/stock")
		//Read
		stockRead := stock.Group("")
		stockRead.Use(roleMiddleware.Handle("stock-reader"))
		{
			stockRead.GET("/list-all-items", stockHandler.GetAllItems)
		}
		//Create
		stockCreate := stock.Group("")
		stockCreate.Use(roleMiddleware.Handle("stock-create"))
		{
			stockCreate.POST("/create-stock-item", stockHandler.CreateStockItem)
		}
		//Update
		stockEdit := stock.Group("")
		stockEdit.Use(roleMiddleware.Handle("stock-edit"))
		{
			stockEdit.PUT("/update-stock-item/:id", stockHandler.UpdateStockItem)
		}
		stockDelete := stock.Group("")
		stockDelete.Use(roleMiddleware.Handle("stock-delete"))
		{
			stockDelete.DELETE("/delete-stock-item/:id", stockHandler.DeleteStockItem)
		}

		stockProduct := v1.Group("/stock-product")
		//Read
		stockProductRead := stockProduct.Group("")
		stockProductRead.Use(roleMiddleware.Handle("stock-product-read"))
		{
			stockProductRead.GET("/list-all-items", stockProductHandler.GetAllProducts)
		}

		categories := v1.Group("/categories")
		categoriesRead := categories.Group("")
		categoriesRead.Use(roleMiddleware.Handle("category-read"))
		{
			categoriesRead.GET("/list-all-items", categoryHandler.List)
			categoriesRead.GET("/list-all", categoryHandler.ListAll)
		}
		categoriesCreate := categories.Group("")
		categoriesCreate.Use(roleMiddleware.Handle("category-create"))
		{
			categoriesCreate.POST("/create", categoryHandler.Create)
		}
		categoriesUpdate := categories.Group("")
		categoriesUpdate.Use(roleMiddleware.Handle("category-update"))
		{
			categoriesUpdate.PUT("/:id", categoryHandler.Update)
		}
		categoriesDelete := categories.Group("")
		categoriesDelete.Use(roleMiddleware.Handle("category-delete"))
		{
			categoriesDelete.DELETE("/:id", categoryHandler.Delete)
		}

		counting := v1.Group("/counting")
		countingRead := counting.Group("")
		countingRead.Use(roleMiddleware.Handle("counting-read"))
		{
			countingRead.GET("/processes", countingHandler.ListProcesses)
			countingRead.GET("/processes/:id", countingHandler.GetProcess)
			countingRead.GET("/processes/:id/items", countingHandler.ListProcessItems)
			countingRead.GET("/stock-items", countingHandler.ListStockItems)
			countingRead.GET("/stock-items/:id", countingHandler.GetStockItemDetail)
			countingRead.GET("/entries", countingHandler.ListIndividualEntries)
			countingRead.GET("/finalized-items", countingHandler.ListFinalizedItems)
		}
		countingCreate := counting.Group("")
		countingCreate.Use(roleMiddleware.Handle("counting-create"))
		{
			countingCreate.POST("/processes", countingHandler.CreateProcess)
			countingCreate.POST("/entries", countingHandler.CreateIndividualEntry)
		}
		countingUpdate := counting.Group("")
		countingUpdate.Use(roleMiddleware.Handle("counting-update"))
		{
			countingUpdate.PUT("/processes/:id", countingHandler.UpdateProcess)
			countingUpdate.PATCH("/processes/:id/cancel", countingHandler.CancelProcess)
			countingUpdate.PATCH("/processes/:id/finalize", countingHandler.FinalizeProcess)
			countingUpdate.POST("/processes/:id/items", countingHandler.AddProcessItem)
			countingUpdate.DELETE("/processes/:id/items/:itemId", countingHandler.DeleteProcessItem)
		}
		countingDelete := counting.Group("")
		countingDelete.Use(roleMiddleware.Handle("counting-admin"))
		{
			countingDelete.DELETE("/processes/:id", countingHandler.DeleteProcess)
		}

		notifications := v1.Group("/notifications")
		notifications.Use(roleMiddleware.Handle("admin"))
		{
			notifications.GET("/settings", notificationHandler.GetSettings)
			notifications.PUT("/settings", notificationHandler.UpdateSettings)
			notifications.GET("/users", notificationHandler.ListUsers)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router.Run(":" + port)
}
