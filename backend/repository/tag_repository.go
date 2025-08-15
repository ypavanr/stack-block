package repository

import (
	"database/sql"
		"github.com/google/uuid"

	"github.com/ypavanr/stack-block/backend/models"
)

type TagRepository interface {
    Create(tag *models.Tag) error
    GetByName(name string) (*models.Tag, error)
    GetAll() ([]models.Tag, error)
    GetOrCreateTag(name string) (*models.Tag, error)
	GetTagByName(name string) (*models.Tag, error)
	CreateTag(name string) (*models.Tag, error) 	
}

type tagRepository struct {
	db *sql.DB
}

func NewTagRepository(db *sql.DB) TagRepository {
	return &tagRepository{db: db}
}

func (r *tagRepository) Create(tag *models.Tag) error {
	query := `INSERT INTO tags (name) VALUES ($1) RETURNING id`
	return r.db.QueryRow(query, tag.Name).Scan(&tag.ID)
}

func (r *tagRepository) GetByName(name string) (*models.Tag, error) {
	query := `SELECT id, name FROM tags WHERE name = $1`
	row := r.db.QueryRow(query, name)

	var tag models.Tag
	err := row.Scan(&tag.ID, &tag.Name)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *tagRepository) GetAll() ([]models.Tag, error) {
	query := `SELECT id, name FROM tags ORDER BY name`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var tag models.Tag
		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}
func (r *tagRepository) GetOrCreateTag(name string) (*models.Tag, error) {
	tag, err := r.GetByName(name)
	if err != nil {
		return nil, err
	}
	if tag != nil {
		return tag, nil
	}

	newTag := &models.Tag{Name: name}
	if err := r.Create(newTag); err != nil {
		return nil, err
	}
	return newTag, nil
}
func (r *tagRepository) GetTagByName(name string) (*models.Tag, error) {
	query := `SELECT id, name FROM tags WHERE name = $1`
	row := r.db.QueryRow(query, name)

	var tag models.Tag
	err := row.Scan(&tag.ID, &tag.Name)
	if err == sql.ErrNoRows {
		return nil, nil 
	}
	if err != nil {
		return nil, err
	}

	return &tag, nil
}

func (r *tagRepository) CreateTag(name string) (*models.Tag, error) {
	tag := &models.Tag{
		ID:   uuid.New(),
		Name: name,
	}
	query := `INSERT INTO tags (id, name) VALUES ($1, $2)`
	_, err := r.db.Exec(query, tag.ID, tag.Name)
	if err != nil {
		return nil, err
	}
	return tag, nil
}