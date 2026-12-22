package controllers

import(
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	
	"github.com/idealana/go-project-management/models"
	"github.com/idealana/go-project-management/services"
	"github.com/idealana/go-project-management/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type CardController struct {
	service services.CardService
	attachmentService services.AttachmentService
	uploadDir string
}

func NewCardController(s services.CardService, a services.AttachmentService, uploadDir string) *CardController {
	return &CardController{service: s, attachmentService: a, uploadDir}
}

func (c *CardController) CreateCard(ctx *fiber.Ctx) error {
	type CreateCardRequest struct {
		ListPublicID string `json:"list_id"`
		Title string `json:"title"`
		Description string `json:"description"`
		DueDate time.Time `json:"due_date"`
		Position int `json:"position"`
	}

	var req CreateCardRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	card := &models.Card{
		Title: req.Title,
		Description: req.Description,
		DueDate: &req.DueDate,
		Position: req.Position,
	}

	if err := c.service.Create(card, req.ListPublicID); err != nil {
		return utils.InternalServerError(ctx, "Failed to create card", err.Error())
	}

	return utils.Success(ctx, "Card Successfully created", card)
}

func (c *CardController) UpdateCard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")

	type updateCardRequest struct {
		ListPublicID string `json:"list_id"`
		Title string `json:"title"`
		Description string `json:"description"`
		DueDate time.Time `json:"due_date"`
		Position int `json:"position"`
	}

	var req updateCardRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid Card ID", err.Error())
	}

	card := &models.Card{
		Title: req.Title,
		Description: req.Description,
		DueDate: &req.DueDate,
		Position: req.Position,
		PublicID: uuid.MustParse(publicID),
	}

	if err := c.service.Update(card, req.ListPublicID); err != nil {
		return utils.InternalServerError(ctx, "Failed to update card", err.Error())
	}

	return utils.Success(ctx, "Card Successfully updated", card)
}

func (c *CardController) DeleteCard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")

	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid Card ID", err.Error())
	}

	card, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Card not found", err.Error())
	}

	if err := c.service.Delete(uint(card.InternalID)); err != nil {
		return utils.InternalServerError(ctx, "Failed to delete card", err.Error())
	}

	return utils.Success(ctx, "Card successfully deleted", publicID)
}

func (c *CardController) GetCardDetail(ctx *fiber.Ctx) error {
	cardPublicID := ctx.Params("id")
	card, err := c.service.GetByPublicID(cardPublicID)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed to get card data", err.Error())
	}

	if card == nil {
		return utils.NotFound(ctx, "Card not found", err.Error())
	}

	return utils.Success(ctx, "Card successfully retrived", card)
}

func (c *CardController) UploadAttachment(ctx *fiber.Ctx) error {
	cardPublicID := ctx.Params("id")
	if cardPublicID == "" {
		return utils.BadRequest(ctx, "card id is required", "Required Field")
	}

	u := ctx.Locals("user")
	if u == nil {
		return utils.Unauthorized(ctx, "Unauthorized")
	}

	token, ok := u.(*jwt.Token)
	if !ok {
		return utils.Unauthorized(ctx, "Unauthorized")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return utils.Unauthorized(ctx, "Unauthorized")
	}

	userPublicID, _ := claims["pub_id"].(string)
	if userPublicID == "" {
		// fallback
		if userID, ok := claims["user_id"].(string); ok && user_id != "" {
			userPublicID = userID
		} else {
			return utils.Unauthorized(ctx, "user id claim not found")
		}
	}

	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		return utils.BadRequest(ctx, "file is required", "Required Field")
	}

	const maxSize = 20 << 20
	if fileHeader.Size > maxSize {
		return utils.BadRequest(ctx, "file too large (max 20MB)", "Maximum Upload Size")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowed := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".pdf": true, ".docx": true, ".xlsx": true}
	if !allowed[ext] {
		return utils.BadRequest("ctx", "file type not allowed", "Invalid File Type")
	}

	if err := os.MkdirAll(c.uploadDir, os.ModePerm); err != nil {
		return utils.InternalServerError(ctx, "cannot create upload dir", "Error")
	}

	dstFilename := uuid.New().String() + ext
	dstPath := filepath.Join(c.uploadDir, dstFilename)

	src, err := fileHeader.Open()
	if err != nil {
		return utils.InternalServerError(ctx, "cannot open uploaded file", "Error")
	}

	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return utils.InternalServerError(ctx, "cannot create destination file", "Error")
	}

	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return utils.InternalServerError(ctx, "cannot save file", "Error")
	}

	attachment, err := c.attachmentService.Create(cardPublicID, userPublicID, dstPath)
	if err != nil {
		_ = os.Remove(dstPath)
		return utils.InternalServerError(ctx, err.Error(), "Error")
	}

	return utils.Created(ctx, "Attachment successfully uploaded", attachment)
}

func (c *CardController) GetAttachments(ctx *fiber.Ctx) error {
	cardPublicID := ctx.Params("id")
	attachments, err := c.attachmentService.GetByCardID(cardPublicID)
	if err != nil {
		return utils.InternalServerError(ctx, err.Error(), "Error")
	}
	return utils.Success(ctx, "Attachment successfully retrived", attachments)
}

func (c *CardController) DeleteAttachment(ctx *fiber.Ctx) error {
	pubIDStr := ctx.Params("attachment_id")
	pubID, err := uuid.Parse(pubIDStr)
	if err != nil {
		return utils.BadRequest("ctx", "Invalid attachment public_id", "Error")
	}

	att, err := c.attachmentService.GetByPublicID(pubID)
	if err != nil {
		return utils.InternalServerError(ctx, err.Error(), "Error")
	}

	if att == nil {
		return utils.NotFound(ctx, "attachment not found")
	}

	u := ctx.Locals("user")
	token, _ := u.(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims)

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return utils.Forbidden(ctx, "Invalid user claims")
	}

	userID := int64(userIDFloat)

	if att.UserID != userID {
		return utils.Forbidden(ctx, "You don't have permission to delete this attachment")
	}

	if err := c.attachmentService.DeleteByPublicID(pubID); err != nil {
		return utils.InternalServerError(ctx, err.Error(), "Error")
	}

	_ = os.Remove(att.File)

	return utils.Success(ctx, "Attachment successfully deleted", nil)
}

func (c *CardController) AddCardLabel(ctx *fiber.Ctx) error {
	cardID := ctx.Params("id")

	var body struct {
		LabelID string `json:"label_id"`
	}

	if err := ctx.BodyParser(&body); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	if err := c.service.AddLabel(cardID, body.LabelID); err != nil {
		return utils.BadRequest(ctx, "Failed to add label", err.Error())
	}

	return utils.Success(ctx, "Label successfully added", nil)
}

func (c *CardController) RemoveCardLabel(ctx *fiber.Ctx) error {
	cardID := ctx.Params("id")

	var body struct {
		LabelID string `json:"label_id"`
	}

	if err := ctx.BodyParser(&body); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	if err := c.service.RemoveLabel(cardID, body.LabelID); err != nil {
		return utils.BadRequest(ctx, "Failed to remove label", err.Error())
	}

	return utils.Success(ctx, "Label successfully removed", nil)
}

func (c *CardController) AddCardAssignee(ctx *fiber.Ctx) error {
	cardID := ctx.Params("id")

	var body struct {
		UserID []string `json:"user_id"`
	}

	if err := ctx.BodyParser(&body); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	if err := c.service.AddAssignees(cardID, body.UserID); err != nil {
		return utils.BadRequest(ctx, "Failed to add assignee", err.Error())
	}

	return utils.Success(ctx, "Assignee successfully added", nil)
}

func (c *CardController) RemoveCardAssignee(ctx *fiber.Ctx) error {
	cardID := ctx.Params("id")

	var body struct {
		UserID string `json:"user_id"`
	}

	if err := ctx.BodyParser(&body); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	if err := c.service.RemoveAssignee(cardID, body.UserID); err != nil {
		return utils.BadRequest(ctx, "Failed to remove assignee", err.Error())
	}

	return utils.Success(ctx, "Assignee successfully removed", nil)
}

func (c *CardController) GetListCards(ctx *fiber.Ctx) error {
	listID := ctx.Params("list_id")
	if _, err := uuid.Parse(listID); err != nil {
		return utils.BadRequest(ctx, "Invalid List ID", err.Error())
	}

	cards, err := c.service.GetByListID(listID)
	if err != nil {
		return utils.NotFound(ctx, "Card not found", err.Error())
	}

	return utils.Success(ctx, "Card successfully retrived", cards)
}

func (c *CardController) UpdateCardPositions(ctx *fiber.Ctx) error {
	listID := ctx.Params("list_id")
	if _, err := uuid.Parse(listID); err != nil {
		return utils.BadRequest(ctx, "Invalid List ID", err.Error())
	}

	var req struct {
		Positions []string `json:"positions"`
	}

	if err := ctx.BodyParser(&req); err != nil {
		return utils.BadRequest(ctx, "Invalid Request Body", err.Error())
	}

	if err := c.service.UpdatePositions(listID, req.Positions); err != nil {
		return utils.BadRequest(ctx, "Failed to update position", err.Error())
	}

	return utils.Success(ctx, "Position successfully updated", nil)
}
