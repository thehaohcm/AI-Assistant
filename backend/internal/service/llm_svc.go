package service
package service

import (
	"fmt"
	"mindvault/internal/core/domain"
)

type LLMService struct {
	// Inject Qdrant client here
}

func NewLLMService() *LLMService {
	return &LLMService{}
}

func (s *LLMService) Ask(req domain.UserRequest) (domain.AIResponse, error) {
	// 1. Logic RAG: Nếu req.UseMemory == true -> Query Qdrant
	context := ""
	if req.UseMemory {
		context = "[MEMORY: User thích học từ vựng về tài chính]"
	}

	// 2. Build Prompt
	finalPrompt := fmt.Sprintf("Context: %s\nUser: %s", context, req.Prompt)
	
	// 3. Call LLM (Mock)
	fmt.Printf(">> Calling LLM with: %s\n", finalPrompt)
	
	return domain.AIResponse{
		Answer: "Đây là câu trả lời giả lập từ AI cho: " + req.Prompt,
		Source: "llm_mock",
	}, nil
}

func (s *LLMService) GenerateQuiz(word string) string {
	return fmt.Sprintf(`{"question": "Nghĩa của từ %s là gì?", "options": ["A", "B", "C"]}`, word)
}