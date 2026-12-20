package controllers

import (
	"math"
	"strconv"
	
	"github.com/idealana/go-project-management/models"
	"github.com/idealana/go-project-management/services"
	"github.com/idealana/go-project-management/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

type BoardController struct {
	service services.BoardService
}

func NewBoardController(s services.BoardService) *BoardController {
	return &BoardController{
		service: s,
	}
}

func (c *BoardController) CreateBoard(ctx *fiber.Ctx) error {
	var userID uuid.UUID
	var err error

	board := new(models.Board)
	user := ctx.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	if err := ctx.BodyParser(&board); err != nil {
		return utils.BadRequest(ctx, "Failed to Parsing Data", err.Error())
	}

	userID, err = uuid.Parse(claims["pub_id"].(string))
	if err != nil {
		return utils.BadRequest(ctx, "Invalid Public ID", err.Error())
	}

	board.OwnerPublicID = userID

	if err := c.service.Create(board); err != nil {
		return utils.BadRequest(ctx, "Failed to Create Board", err.Error())
	}

	return utils.Created(ctx, "Board Successfully Created", board)
}

func (c *BoardController) UpdateBoard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	board := new(models.Board)

	if err := ctx.BodyParser(&board); err != nil {
		return utils.BadRequest(ctx, "Failed to Parsing Data", err.Error())
	}
	
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid ID", err.Error())
	}

	existingBoard, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Board not found", err.Error())
	}

	board.InternalID = existingBoard.InternalID
	board.PublicID = existingBoard.PublicID

	if err := c.service.Update(board); err != nil {
		return utils.BadRequest(ctx, "Failed to Update Data", err.Error())
	}

	board.OwnerID = existingBoard.OwnerID
	board.OwnerPublicID = existingBoard.OwnerPublicID
	board.CreatedAt = existingBoard.CreatedAt

	return utils.Success(ctx, "Board Successfully Updated", board)
}

func (c *BoardController) AddBoardMembers(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	var userIDs []string

	if err := ctx.BodyParser(&userIDs); err != nil {
		return utils.BadRequest(ctx, "Failed to Parsing Data", err.Error())
	}

	if err := c.service.AddMembers(publicID, userIDs); err != nil {
		return utils.BadRequest(ctx, "Failed to Add Member", err.Error())
	}

	return utils.Success(ctx, "Member Successfully Added", nil)
}

func (c *BoardController) RemoveBoardMembers(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	var userIDs []string

	if err := ctx.BodyParser(&userIDs); err != nil {
		return utils.BadRequest(ctx, "Failed to Parsing Data", err.Error())
	}

	if err := c.service.RemoveMembers(publicID, userIDs); err != nil {
		return utils.BadRequest(ctx, "Failed to Delete Member", err.Error())
	}

	return utils.Success(ctx, "Member Successfully Deleted", nil)
}

func (c *BoardController) GetMyBoardPagination(ctx *fiber.Ctx) error {
	user := ctx.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	userID := claims["pub_id"].(string)

	if _, err := uuid.Parse(userID); err != nil {
		return utils.BadRequest(ctx, "Invalid Public ID", err.Error())
	}

	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	offset := (page - 1) * limit

	filter := ctx.Query("filter", "")
	sort := ctx.Query("sort", "")

	boards, total, err := c.service.GetAllByUserPagination(userID, filter, sort, limit, offset)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed to get data", err.Error())
	}

	meta := utils.PaginationMeta{
		Page: page,
		Limit: limit,
		Total: int(total),
		TotalPage: int(math.Ceil(float64(total) / float64(limit))),
		Filter: filter,
		Sort: sort,
	}

	if total == 0 {
		return utils.NotFoundPagination(ctx, "Data not found", boards, meta)
	}
	return utils.SuccessPagination(ctx, "Success", boards, meta)
}

func (c *BoardController) GetBoards(ctx *fiber.Ctx) error {
	boards, err := c.service.GetAll()
	if err != nil {
		return utils.InternalServerError(ctx, "Failed to retrive data", err.Error())
	}

	return utils.Success(ctx, "Data successfully retrived", boards)
}

func (c *BoardController) GetBoardsPaginate(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	offset := (page - 1) * limit

	filter := ctx.Query("filter", "")
	sort := ctx.Query("sort", "")

	boards, total, err := c.service.GetAllPaginate(filter, sort, limit, offset)
	if err != nil {
		return utils.InternalServerError(ctx, "Failed to retrive data", err.Error())
	}

	meta := utils.PaginationMeta{
		Page: page,
		Limit: limit,
		Total: int(total),
		TotalPage: int(math.Ceil(float64(total) / float64(limit))),
		Filter: filter,
		Sort: sort,
	}

	if total == 0 {
		return utils.NotFoundPagination(ctx, "Data not found", boards, meta)
	}

	return utils.SuccessPagination(ctx, "Data successfully retrived", boards, meta)
}

func (c *BoardController) GetBoard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid ID", err.Error())
	}

	board, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Board not found")
	}

	return utils.Success(ctx, "Data successfully retrived", board)
}

func (c *BoardController) DeleteBoard(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid ID", err.Error())
	}

	board, err := c.service.GetByPublicID(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Board not found", err.Error())
	}

	if err := c.service.Delete(uint(board.InternalID)); err != nil {
		return utils.BadRequest(ctx, "Failed to delete board", err.Error())
	}

	return utils.Success(ctx, "Board successfully deleted", publicID)
}

func (c *BoardController) GetBoardMembers(ctx *fiber.Ctx) error {
	publicID := ctx.Params("id")
	if _, err := uuid.Parse(publicID); err != nil {
		return utils.BadRequest(ctx, "Invalid ID", err.Error())
	}

	members, err := c.service.GetMembers(publicID)
	if err != nil {
		return utils.NotFound(ctx, "Members not found")
	}

	var userResponse []models.UserResponse
	_ = copier.Copy(&userResponse, &members)

	return utils.Success(ctx, "Members successfully retrived", userResponse)
}
