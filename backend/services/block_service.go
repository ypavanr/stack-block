package service

import (
	"github.com/ypavanr/stack-block/backend/models"
	"github.com/ypavanr/stack-block/backend/repository"
)

type BlockService interface {
	CreateBlock(block *models.Block, tags []string) error
	SearchBlocks(keyword string, tags []string) ([]models.Block, error) // fix here
	GetAllBlocks() ([]models.Block, error)
}


type blockService struct {
	blockRepo repository.BlockRepository
	tagRepo   repository.TagRepository
}

func NewBlockService(blockRepo repository.BlockRepository, tagRepo repository.TagRepository) BlockService {
	return &blockService{
		blockRepo: blockRepo,
		tagRepo:   tagRepo,
	}
}

func (s *blockService) CreateBlock(block *models.Block, tags []string) error {
	return s.blockRepo.CreateBlock(block, tags)
}

func (s *blockService) SearchBlocks(keyword string, tags []string) ([]models.Block, error) {
	return s.blockRepo.SearchBlocks(keyword, tags)
}

func (s *blockService) GetAllBlocks() ([]models.Block, error) {
	return s.blockRepo.GetAllBlocks()
}
