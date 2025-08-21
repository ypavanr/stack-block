package handlers

import (
	"encoding/json"
	"net/http"
    "strings"
	"github.com/google/uuid"
	"github.com/ypavanr/stack-block/backend/models"
	"github.com/ypavanr/stack-block/backend/services"
)

type BlockHandler struct {
	Service service.BlockService
}

func NewBlockHandler(s service.BlockService) *BlockHandler {
	return &BlockHandler{Service: s}
}

func (h *BlockHandler) CreateBlock(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Question string   `json:"question"`
		Answer   string   `json:"answer"`
		Tags     []string `json:"tags"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	block := &models.Block{
		ID:       uuid.New(),
		Question: input.Question,
		Answer:   input.Answer,
	}

	if err := h.Service.CreateBlock(block, input.Tags); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(block)
}

func (h *BlockHandler) SearchBlocks(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("keyword")
	tagsParam := r.URL.Query().Get("tags") // e.g. "javascript,frontend"

	var tags []string
	if tagsParam != "" {
		tags = strings.Split(tagsParam, ",") // ["javascript", "frontend"]
	}

	blocks, err := h.Service.SearchBlocks(keyword, tags) // ✅ now passing []string
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(blocks)
}

func (h *BlockHandler) ListBlocks(w http.ResponseWriter, r *http.Request) {
	blocks, err := h.Service.GetAllBlocks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(blocks)
}
