package service

import (
	"github.com/ypavanr/stack-block/backend/models"
	"github.com/ypavanr/stack-block/backend/repository"
)

type TagService interface {
	CreateTag(name string) (*models.Tag, error)
	GetTagByName(name string) (*models.Tag, error)
	ListTags() ([]models.Tag, error)
}

type tagService struct {
	repo repository.TagRepository
}

func NewTagService(repo repository.TagRepository) TagService {
	return &tagService{repo: repo}
}

func (s *tagService) CreateTag(name string) (*models.Tag, error) {
	existing, err := s.repo.GetByName(name)
	if err == nil && existing != nil {
		return existing, nil
	}

	tag := &models.Tag{Name: name}
	err = s.repo.Create(tag)
	if err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *tagService) GetTagByName(name string) (*models.Tag, error) {
	return s.repo.GetByName(name)
}

func (s *tagService) ListTags() ([]models.Tag, error) {
	return s.repo.GetAll()
}
