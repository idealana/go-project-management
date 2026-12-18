package controllers

import (
	"github.com/idealana/go-project-management/models"
	"github.com/idealana/go-project-management/services"
	"github.com/idealana/go-project-management/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CommentController struct {
	service services.CommentService
}

func NewCommentController(
	s services.CommentService,
) *CommentController {
	return &CommentController{
		service: s,
	}
}

func (c *CommentController) CreateComment(ctx *fiber.Ctx) error {
	comment := new(models.Comment)
	if err := ctx.BodyParser(comment); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	userID := ctx.Locals("userID").(string)
	comment.UserPubID = uuid.MustParse(userID)

	if err := c.service.Create(comment); err != nil {
		return utils.BadRequest(ctx, "Failed to create comment", err.Error())
	}

	return utils.Created(ctx, "Comment successfully created", comment)
}

func (c *CommentController) GetCardComments(ctx *fiber.Ctx) error {
	cardID := ctx.Params("card_id")
	if _, err := uuid.Parse(cardID); err != nil {
		return utils.BadRequest(ctx, "Invalid card id", err.Error())
	}

	comments, err := c.service.GetByCardID(cardID)
	if err != nil {
		return utils.NotFound(ctx, "Comment not found")
	}

	return utils.Success(ctx, "Comment successfully retrived", comments)
}

func (c *CommentController) UpdateComment(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	comment := new(models.Comment)

	if err := ctx.BodyParser(comment); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid ID", err.Error())
	}

	existingComment, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Comment not found")
	}

	userID := ctx.Locals("userID").(string)
	if userID != existingComment.UserPubID.String() {
		return utils.Unauthorized(ctx, "You do not have access to edit this comment")
	}

	comment.InternalID = existingComment.InternalID
	comment.PublicID = existingComment.PublicID

	if err := c.service.Update(comment); err != nil {
		return utils.InternalServerError(ctx, "Failed to update comment", err.Error())
	}

	return utils.Success(ctx, "Comment successfully updated", comment)
}

func (c *CommentController) DeleteComment(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid ID", err.Error())
	}

	comment, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Comment not found")
	}

	userID := ctx.Locals("userID").(string)
	if userID != comment.UserPubID.String() {
		return utils.Unauthorized(ctx, "You do not have access to edit this comment")
	}

	if err := c.service.Delete(uint(comment.InternalID)); err != nil {
		return utils.InternalServerError(ctx, "Failed to delete comment", err.Error())
	}

	return utils.Success(ctx, "Comment successfully deleted", publicID)
}
