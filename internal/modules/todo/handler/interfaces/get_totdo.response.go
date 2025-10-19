package interfaces

import "time"

type GetTodoResponse struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToResponse(id int, title string, description string, createdAt time.Time, updatedAt time.Time) *GetTodoResponse {
	return &GetTodoResponse{id, title, description, createdAt, updatedAt}
}
