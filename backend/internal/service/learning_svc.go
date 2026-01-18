// Endpoint: GET /next-task
func (s *LearningService) GetNextTask(userID string) (*TaskResponse, error) {

	// 1. Check SQLite for Vocab items where due_at < NOW
	overdueItems, err := s.repo.GetOverdueItems(userID, time.Now())

	if len(overdueItems) > 0 {
		// PRIORITY 1: Vocabulary Review
		item := overdueItems[0] // Pick most urgent

		// 2. Trigger AI Generation (Lazy generation)
		// We don't store the question, we generate it fresh to avoid staleness
		question, err := s.llm.GenerateQuiz(item.Word, item.Context)

		return &TaskResponse{
			HasTask:  true,
			TaskType: "vocab",
			Summary:  "Time to review: " + item.Word,
			Payload:  question,
		}, nil
	}

	// PRIORITY 2: Check for proactive insights (optional advanced feature)
	// e.g., if market data in context changed (requires background job to update context)

	return &TaskResponse{HasTask: false}, nil
}

// Endpoint: POST /schedule (User answered a quiz)
func (s *LearningService) UpdateSchedule(userID string, wordID string, performanceScore int) {
	item := s.repo.GetItem(wordID)

	// Apply SM-2 Algorithm or simplified Ebbinghaus
	// interval = previous_interval * ease_factor
	newInterval, newEase := CalculateNextReview(item.Interval, item.Ease, performanceScore)

	item.DueAt = time.Now().Add(newInterval)
	s.repo.Update(item)
}