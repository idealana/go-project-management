package services

import (
	"errors"
	"time"

	"github.com/idealana/go-project-management/models"
	"github.com/idealana/go-project-management/repositories"

	"github.com/google/uuid"
)

type AttachmentService interface {
	GetByCardID(cardPublicID string) ([]models.CardAttachment, error)
	GetByID(id uint) (*models.CardAttachment, error)
	Create(cardPublicID string, userPublicID string, filename string) (*models.CardAttachment, error)
	Delete(id uint) error
	GetByPublicID(publicID uuid.UUID) (*models.CardAttachment, error)
	DeleteByPublicID(publicID uuid.UUID) error
}

type attachmentService struct {
	attachmentRepo repositories.AttachmentRepository
	cardRepo repositories.CardRepository
	userRepo repositories.UserRepository
}

func NewAttachmentService(
	attachmentRepo repositories.AttachmentRepository,
	cardRepo repositories.CardRepository,
	userRepo repositories.UserRepository,
) AttachmentService {
	return attachmentService{
		attachmentRepo,
		cardRepo,
		userRepo,
	}
}

func (s *attachmentService) GetByCardID(cardPublicID string) ([]models.CardAttachment, error) {
	_, err := s.cardRepo.FindCardByPublicID(cardPublicID)
	if err != nil {
		return nil, errors.New("card not found")
	}
	return s.attachmentRepo.FindByCardID(cardPublicID)
}

func (s *attachmentService) GetByID(id uint) (*models.CardAttachment, error) {
	return s.attachmentRepo.FindByID(id)
}

func (s *attachmentService) Create(cardPublicID string, userPublicID string, filename string) (*models.CardAttachment, error) {
	card, err := s.cardRepo.FindCardByPublicID(cardPublicID)
	if err != nil {
		return nil, errors.New("card not found")
	}

	user, err := s.userRepo.FindByPublicID(userPublicID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	attach := &models.CardAttachment{
		PublicID: uuid.New(),
		CardID: card.InternalID,
		UserID: user.InternalID,
		File: filename,
		CreatedAt: time.Now(),
	}

	if err := s.attachmentRepo.Create(attach); err != nil {
		return nil, err
	}
	return attach, nil
}

func (s *attachmentService) Delete(id uint) error {
	return s.attachmentRepo.Delete(id)
}

func (s *attachmentService) GetByPublicID(publicID uuid.UUID) (*models.CardAttachment, error) {
	return s.attachmentRepo.FindByPublicID(publicID)
}

func (s *attachmentService) DeleteByPublicID(publicID uuid.UUID) error {
	return s.attachmentRepo.DeleteByPublicID(publicID)
}
