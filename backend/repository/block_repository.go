package repository

import (
	"fmt"
	"database/sql"
	 "github.com/lib/pq"
	"github.com/ypavanr/stack-block/backend/models"
)

type BlockRepository interface {
	CreateBlock(block *models.Block, tags []string) error
	SearchBlocks(keyword string, tags []string) ([]models.Block, error) // changed here
	GetAllBlocks() ([]models.Block, error)
}


type blockRepository struct {
	db *sql.DB
}

func NewBlockRepository(db *sql.DB) BlockRepository {
	return &blockRepository{db: db}
}

func (r *blockRepository) CreateBlock(block *models.Block, tags []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	err = tx.QueryRow(
		`INSERT INTO blocks (id, question, answer) VALUES ($1, $2, $3) RETURNING id`,
		block.ID, block.Question, block.Answer,
	).Scan(&block.ID)
	if err != nil {
		tx.Rollback()
		return err
	}

	for _, tag := range tags {
		var tagID string
		err := tx.QueryRow(`INSERT INTO tags (name) VALUES ($1)
		                    ON CONFLICT (name) DO UPDATE SET name=EXCLUDED.name
		                    RETURNING id`, tag).Scan(&tagID)
		if err != nil {
			tx.Rollback()
			return err
		}

		_, err = tx.Exec(`INSERT INTO block_tags (block_id, tag_id) VALUES ($1, $2)`,
			block.ID, tagID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *blockRepository) SearchBlocks(keyword string, tags []string) ([]models.Block, error) {
    query := `
        SELECT b.id, b.question, b.answer,
               COALESCE(array_agg(t.name) FILTER (WHERE t.name IS NOT NULL), '{}') AS tags
        FROM blocks b
        LEFT JOIN block_tags bt ON b.id = bt.block_id
        LEFT JOIN tags t ON t.id = bt.tag_id
        WHERE ($1 = '' OR b.question_search_vector @@ plainto_tsquery($1))
    `

    args := []interface{}{keyword}
    argPos := 2

    if len(tags) > 0 {
        query += fmt.Sprintf(`
            AND EXISTS (
                SELECT 1 FROM block_tags bt2
                JOIN tags t2 ON t2.id = bt2.tag_id
                WHERE bt2.block_id = b.id
                  AND t2.name = ANY($%d)
            )`, argPos)
        args = append(args, pq.Array(tags))
    }

    query += " GROUP BY b.id, b.question, b.answer"

    rows, err := r.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var blocks []models.Block
    for rows.Next() {
        var block models.Block
        var blockTags []string
        if err := rows.Scan(&block.ID, &block.Question, &block.Answer, pq.Array(&blockTags)); err != nil {
            return nil, err
        }
        block.Tags = blockTags
        blocks = append(blocks, block)
    }
    return blocks, nil
}


func (r *blockRepository) GetAllBlocks() ([]models.Block, error) {
    query := `
        SELECT b.id, b.question, b.answer,
               COALESCE(array_agg(t.name) FILTER (WHERE t.name IS NOT NULL), '{}') AS tags
        FROM blocks b
        LEFT JOIN block_tags bt ON b.id = bt.block_id
        LEFT JOIN tags t ON t.id = bt.tag_id
        GROUP BY b.id
    `
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var blocks []models.Block
    for rows.Next() {
        var block models.Block
        var tags []string
        if err := rows.Scan(&block.ID, &block.Question, &block.Answer, pq.Array(&tags)); err != nil {
            return nil, err
        }
        block.Tags = tags
        blocks = append(blocks, block)
    }
    return blocks, nil
}

