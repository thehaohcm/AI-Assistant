package handler
package handler

import (
	"encoding/json"
	"net/http"
	"mindvault/internal/core/domain"
	"mindvault/internal/service"
)

type APIHandler struct {
	llmSvc *service.LLMService
}

func NewAPIHandler(llm *service.LLMService) *APIHandler {
	return &APIHandler{llmSvc: llm}
}

// POST /ask
func (h *APIHandler) HandleAsk(w http.ResponseWriter, r *http.Request) {
	var req domain.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	resp, _ := h.llmSvc.Ask(req)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GET /next-task
func (h *APIHandler) HandleNextTask(w http.ResponseWriter, r *http.Request) {
	// Logic kiểm tra DB xem có từ vựng nào đến hạn không (Mock)
	// Giả sử luôn có task để test notification
	resp := domain.TaskResponse{
		HasTask:  true,
		TaskType: "vocab",
		Summary:  "Review: Serendipity",
		Payload:  h.llmSvc.GenerateQuiz("Serendipity"),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}