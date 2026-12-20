package repositories

import (
  "strings"
  "time"

  "github.com/idealana/go-project-management/config"
  "github.com/idealana/go-project-management/models"
)

type BoardRepository interface {
  Create(board *models.Board) error
  Update(board *models.Board) error
  Delete(id uint) error
  FindAll() ([]models.Board, error)
  FindByPublicID(publicID string) (*models.Board, error)
  AddMember(boardID uint, userIDs []uint) error
  RemoveMembers(boardID uint, userIDs []uint) error
  FindAllByUserPagination(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error)
  FindAllPaginate(filter, sort string, limit, offset int) ([]models.Board, int64, error)
}

type boardRepository struct {
}

func NewBoardRepository() BoardRepository {
  return &boardRepository{};
}

func (r *boardRepository) Create(board *models.Board) error {
  return config.DB.Create(board).Error
}

func (r *boardRepository) Update(board *models.Board) error {
  return config.DB.
    Model(&models.Board{}).
    Where("public_id = ?", board.PublicID).
    Updates(map[string]interface{}{
      "title": board.Title,
      "description": board.Description,
      "due_date": board.DueDate,
    }).
    Error
}

func (r *boardRepository) Delete(id uint) error {
  return config.DB.Delete(&models.Board{}, id).Error
}

func (r *boardRepository) FindAll() ([]models.Board, error) {
	var boards []models.Board
	err := config.DB.Find(&boards).Error
	return boards, err
}

func (r *boardRepository) FindByPublicID(publicID string) (*models.Board, error) {
	var board models.Board
  err := config.DB.
		Where("public_id = ?", publicID).
		First(&board).
		Error
	
	return &board, err
}

func (r *boardRepository) AddMember(boardID uint, userIDs []uint) error {
	if len(userIDs) == 0 {
		return nil
	}

	now := time.Now()
	var members []models.BoardMember

	for _, userID := range userIDs {
		members = append(members, models.BoardMember{
			BoardID: int64(boardID),
			UserID: int64(userID),
			JoinedAt: now,
		})
	}

	return config.DB.Create(&members).Error
}

func (r *boardRepository) RemoveMembers(boardID uint, userIDs []uint) error {
  if len(userIDs) == 0 {
    return nil
  }

  return config.DB.
    Where("board_internal_id = ? AND user_internal_id IN (?)", boardID, userIDs).
    Delete(&models.BoardMember{}).
    Error
}

func (r *boardRepository) FindAllByUserPagination(userPublicID, filter, sort string, limit, offset int) ([]models.Board, int64, error) {
  var boards []models.Board
	var total int64

	db := config.DB.
    Model(&models.Board{}).
    Where("owner_public_id = ? OR internal_id IN (" +
      "SELECT board_members.board_internal_id FROM board_members " +
      "JOIN users ON users.internal_id = board_members.user_internal_id " +
      "WHERE users.public_id = ?)", userPublicID, userPublicID)

	if filter != "" {
		db = db.Where("title Ilike ?", "%" + filter + "%")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if sort != "" {
		if sort == "-id" {
			sort = "-internal_id"
		} else if sort == "id" {
			sort = "internal_id"
		}

		if strings.HasPrefix(sort, "-") {
			sort = strings.TrimPrefix(sort, "-") + " DESC"
		} else {
			sort += " ASC"
		}

		db = db.Order(sort)

	} else {
    db = db.Order("created_at DESC")
  }

	err := db.Limit(limit).
		Offset(offset).
		Find(&boards).
		Error

	return boards, total, err
}

func (r *boardRepository) FindAllPaginate(filter, sort string, limit, offset int) ([]models.Board, int64, error) {
	var boards []models.Board
	var total int64

	query := config.DB.Model(&models.Board{})

	if filter != "" {
		query = query.Where("title ILIKE ?", "%"+filter+"%")
	}

	if err := query.Count(%total).Error; err != nil {
		return nil, 0, err
	}

	if sort != "" {
		query = query.Order(sort)
	} else {
		query = query.Order("created_at DESC")
	}

	if err := query.Limit(limit).Offset(offset).Find(&boards).Error; err != nil {
		return nil, 0, err
	}

	return boards, total, nil
}
