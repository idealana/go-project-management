package routes

import (
	"log"

	"github.com/idealana/go-project-management/config"
	"github.com/idealana/go-project-management/controllers"
	"github.com/idealana/go-project-management/middleware"
	"github.com/idealana/go-project-management/utils"

	"github.com/gofiber/fiber/v2"
	jwtWare "github.com/gofiber/jwt/v3"
	"github.com/joho/godotenv"
)

func Setup(app *fiber.App,
	uc *controllers.UserController,
	bc *controllers.BoardController,
	lc *controllers.ListController,
	cc *controllers.CardController,
	cmc *controllers.CommentController,
) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .env file")
	}

	app.Post("/v1/auth/register", uc.Register)
	app.Post("/v1/auth/login", uc.Login)

	api := app.Group("/api/v1", jwtWare.New(jwtWare.Config{
		SigningKey: []byte(config.AppConfig.JWTSecret),
		ContextKey: "user",
		ErrorHandler: func (ctx *fiber.Ctx, err error) error {
			return utils.Unauthorized(ctx, "Unauthorized", err.Error())
		},
	}))

	userGroup := api.Group("/users")
	userGroup.Get("/", middleware.RoleMiddleware("admin"), uc.GetUsers)
	userGroup.Get("/page", middleware.RoleMiddleware("admin"), uc.GetUserPagination)
	userGroup.Get("/:id", uc.GetUser)
	userGroup.Post("/", middleware.RoleMiddleware("admin"), uc.CreateUser)
	userGroup.Put("/:id", middleware.RoleMiddlewareWithException("admin"), uc.UpdateUser)
	userGroup.Delete("/:id", middleware.RoleMiddleware("admin"), uc.DeleteUser)

	boardGroup := api.Group("/boards")
	boardGroup.Get("/", middleware.RoleMiddleware("admin"), bc.GetBoardsPaginate)
	boardGroup.Get("/all", middleware.RoleMiddleware("admin"), bc.GetBoards)
	boardGroup.Get("/me", bc.GetMyBoardPagination)
	boardGroup.Get("/:id", bc.GetBoard)
	boardGroup.Get("/:id/members", bc.GetBoardMembers)
	boardGroup.Get("/:board_id/lists", lc.GetListOnBoard)
	boardGroup.Post("/", bc.CreateBoard)
	boardGroup.Post("/:id/members", bc.AddBoardMembers)
	boardGroup.Put("/:id", bc.UpdateBoard)
	boardGroup.Put("/:board_id/positions", lc.UpdateListPosition)
	boardGroup.Delete("/:id", bc.DeleteBoard)
	boardGroup.Delete("/:id/members", bc.RemoveBoardMembers)

	listGroup := api.Group("/lists")
	listGroup.Post("/", lc.CreateList)
	listGroup.Put("/:id", lc.UpdateList)
	listGroup.Delete("/:id", lc.DeleteList)

	listGroup.Get("/:list_id/cards", cc.GetListCards)
	listGroup.Put("/:list_id/positions", cc.UpdateCardPositions)

	cardGroup := api.Group("/cards")
	cardGroup.Get("/:id", cc.GetCardDetail)
	cardGroup.Post("/", cc.CreateCard)
	cardGroup.Post("/:id/labels", cc.AddCardLabel)
	cardGroup.Put("/:id", cc.UpdateCard)
	cardGroup.Delete("/:id", cc.DeleteCard)
	cardGroup.Delete("/:id/labels", cc.RemoveCardLabel)

	cardGroup.Post("/:id/assignees", cc.AddCardAssignee)
	cardGroup.Delete("/:id/assignees", cc.RemoveCardAssignee)

	cardGroup.Get("/:id/attachments", cc.GetAttachments)
	cardGroup.Post("/:id/attachments", cc.UploadAttachments)
	cardGroup.Delete("/:card_id/attachments/:attachment_id", cc.DeleteAttachment)

	commentGroup := api.Group("/comments")
	commentGroup.Post("/", cmc.CreateComment)
	commentGroup.Put("/:id", cmc.UpdateComment)
	commentGroup.Delete("/:id", cmc.DeleteComment)

	// nested under cards
	cardGroup.Get("/:card_id/comments", cmc.GetCardComments)
}
