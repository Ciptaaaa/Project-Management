package routes

import (
	"time"

	"github.com/Ciptaaaa/Project-Management.git/controllers"
	"github.com/Ciptaaaa/Project-Management.git/middleware"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

func Setup(app *fiber.App,
	userControl *controllers.UserController,
	boardControl *controllers.BoardController,
	listControl *controllers.ListController,
	controllerControl *controllers.CardController,
	labelControl *controllers.LabelController,
	attachmentControl *controllers.AttachmentController,
	commentControl *controllers.CommentController,
	checklistControl *controllers.ChecklistController,
) {
	authLimiter := limiter.New(limiter.Config{
		Max:        20,
		Expiration: 1 * time.Minute,
	})

	app.Post("/v1/auth/register", authLimiter, userControl.Register)
	app.Post("/v1/auth/login", authLimiter, userControl.Login)
	app.Post("/v1/auth/refresh", authLimiter, userControl.RefreshToken)
	app.Post("/v1/auth/logout", userControl.Logout)

	//JWT PROTECTED ROUTES v2 
// 	api:= app.Group("/api/v1", jwtware.New(jwtware.Config{
// 		SigningKey: jwtware.SigningKey{
// 			Key: []byte(config.AppConfig.JWTSecret),
// 		},
// 		ContextKey:"user",
// 	  ErrorHandler: func(ctx *fiber.Ctx, err error) error {
//     return utils.Unauthorized(ctx, "Error Unauthorized!", err.Error())
// },
// 	}))

//go fiber v3 harus pake middleware
	api:= app.Group("/api/v1", middleware.JWTProtected())

	//auth me endpoint - protected by JWT middleware
	api.Get("/auth/me", userControl.Me)

	//user group
	userGroup:= api.Group("/users")
	userGroup.Get("/page", userControl.GetUserPagination) // api/v1/users/page
	userGroup.Get("/:id", userControl.GetUser) // api/v1/users/:id
	userGroup.Put("/:id", userControl.UpdateUser)// update user
	userGroup.Delete("/:id",userControl.DeleteUser)//delete user soft deleted 


	//board group
	boardGroup := api.Group("/boards")
	boardGroup.Post("/",boardControl.CreateBoard)
	boardGroup.Get("/my",boardControl.GetMyBoardPaginate)
	boardGroup.Get("/:id", boardControl.GetBoardDetail)
	boardGroup.Put("/:id",boardControl.UpdateBoard)
	boardGroup.Delete("/:id", boardControl.DeleteBoard)
	boardGroup.Get("/:id/members", boardControl.GetBoardMembers)
	boardGroup.Post("/:id/members", boardControl.AddBoardMembers)
	boardGroup.Delete("/:id/members", boardControl.RemoveBoardMembers)
	boardGroup.Get("/:board_id/lists",listControl.GetListOnBoard)
	boardGroup.Get("/:board_id/cards", controllerControl.SearchBoardCards)
	boardGroup.Put("/:board_id/position",listControl.UpdateListPosition)

	//list group
	listGroup := api.Group("/lists")
	listGroup.Post("/",listControl.CreateList)
	listGroup.Put("/:id",listControl.UpdateList)
	listGroup.Delete("/:id",listControl.DeleteList)
	listGroup.Get("/:list_id/cards",controllerControl.GetListCard)
	listGroup.Put("/:list_id/positions",controllerControl.UpdatePosition) 	

	//Card group
	cardGroup:= api.Group("/cards")
	cardGroup.Post("/",controllerControl.CreateCard)
	cardGroup.Put("/:id",controllerControl.UpdateCard)
	cardGroup.Delete("/:id",controllerControl.DeleteCard)
	cardGroup.Get("/:id",controllerControl.GetCardDetail)
	cardGroup.Post("/:id/labels", controllerControl.AddCardLabel)
	cardGroup.Delete("/:id/labels", controllerControl.RemoveCardLabel)

	//Assign user to card
	cardGroup.Post("/:id/assignees", controllerControl.AssignCardUser)
	cardGroup.Delete("/:id/assignees", controllerControl.UnassignCardUser)
		
	//Attachment group
	cardGroup.Post("/:id/attachments", attachmentControl.UploadAttachments)
	cardGroup.Get("/:id/attachments", attachmentControl.GetAttachments)
	cardGroup.Delete("/:card_id/attachments/:attachment_id", attachmentControl.DeleteAttachments)

	//coment group
	cardGroup.Post("/:id/comments", commentControl.CreateComment)
	cardGroup.Get("/:id/comments", commentControl.GetComments)
	cardGroup.Put("/:id/comments/:comment_id", commentControl.UpdateComment)
	cardGroup.Delete("/:id/comments/:comment_id", commentControl.DeleteComment)

	//checklist group
	cardGroup.Post("/:id/checklists", checklistControl.CreateChecklist)
	cardGroup.Get("/:id/checklists", checklistControl.GetChecklists)
	cardGroup.Put("/:id/checklists/:checklist_id", checklistControl.UpdateChecklist)
	cardGroup.Delete("/:id/checklists/:checklist_id", checklistControl.DeleteChecklist)

	//label group 
	labelGroup := api.Group("/labels")
	labelGroup.Post("/",labelControl.CreateLabel)
	labelGroup.Get("/",labelControl.GetAllLabels)
	labelGroup.Get("/:id",labelControl.GetLabelByID)
	labelGroup.Put("/:id",labelControl.UpdateLabel)
	labelGroup.Delete("/:id",labelControl.DeleteLabel)
}
