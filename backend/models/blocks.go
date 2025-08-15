package models

import (
	"github.com/google/uuid"
)

type Block struct {
	ID        uuid.UUID `json:"id"`
	Question  string    `json:"question"`
	Answer    string    `json:"answer"`
	    Tags     []string `json:"tags"`
}