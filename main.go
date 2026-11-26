package main

import (
	"log"
	"strings"

	"github.com/Ciptaaaa/Project-Management.git/config"
	"github.com/Ciptaaaa/Project-Management.git/controllers"
	"github.com/Ciptaaaa/Project-Management.git/database/seed"
	"github.com/Ciptaaaa/Project-Management.git/repositories"
	"github.com/Ciptaaaa/Project-Management.git/routes"
	"github.com/Ciptaaaa/Project-Management.git/services"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
)

func main() {
	config.LoadEnv()
	config.ConnectDB()
	seed.SeedAdmin()
	app := fiber.New()
	app.Use(helmet.New(helmet.Config{
		CrossOriginResourcePolicy: "cross-origin",
	}))
	var allowedOrigins []string
	for _, o := range strings.Split(config.AppConfig.FrontendURL, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			allowedOrigins = append(allowedOrigins, trimmed)
		}
	}
	log.Printf("CORS allowed origins: %q", allowedOrigins)
	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowCredentials: true,
	}))
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	//repositories
	userRepo := repositories.NewUserRepository()
	boardRepo := repositories.NewBoardRepository()
	boardMemberRepo := repositories.NewBoardMemberRepository()
	listPosRepo := repositories.NewListPositionRepository()
	listRepo := repositories.NewListRepository()
	labelRepo := repositories.NewLabelRepository()
	cardRepo := repositories.NewCardRepository()
	attachmentRepo := repositories.NewAttachmentRepository(config.DB)
	commentRepo := repositories.NewCommentRepository()

	//authz
	authzService := services.NewAuthzService(boardRepo, boardMemberRepo, listRepo, cardRepo, userRepo, attachmentRepo)

	//user
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	//board
	boardService := services.NewBoardService(boardRepo, userRepo, boardMemberRepo)
	boardController := controllers.NewBoardController(boardService, authzService)

	//list
	listService := services.NewListService(listRepo, boardRepo, listPosRepo)
	listController := controllers.NewListController(listService, authzService)

	//label
	labelService := services.NewLabelService(labelRepo)
	labelController := controllers.NewLabelController(labelService)

	//card
	cardService := services.NewCardService(cardRepo, listRepo, userRepo, labelRepo)
	cardController := controllers.NewCardController(cardService, authzService)

	//attachment
	attachmentService := services.NewAttachmentService(attachmentRepo, cardRepo, userRepo)
	attachmentController := controllers.NewAttachmentController(attachmentService, authzService)

	//comment
	commentService := services.NewCommentService(commentRepo, cardRepo, userRepo, listRepo, boardRepo)
	commentController := controllers.NewCommentController(commentService, authzService)

	//checklist
	checklistRepo := repositories.NewChecklistRepository()
	checklistService := services.NewChecklistService(checklistRepo, cardRepo)
	checklistController := controllers.NewChecklistController(checklistService, authzService)

	routes.Setup(app, userController, boardController, listController, cardController, labelController, attachmentController, commentController, checklistController)

	port:= config.AppConfig.AppPort
	log.Println("Server is running on port:",port)

	log.Fatal(app.Listen(":"+port))
}