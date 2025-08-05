package intents

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wirnat/kattie"
)

// TodoIntent demonstrates a more complex intent that manages a todo list
type TodoIntent struct {
	storage *TodoStorage
}

// NewTodoIntent creates a new todo intent
func NewTodoIntent() *TodoIntent {
	return &TodoIntent{
		storage: NewTodoStorage(),
	}
}

// TodoParams defines the parameters for todo operations
type TodoParams struct {
	Action      string `json:"action" validate:"required" enum:"add,list,complete,delete,get" description:"Action to perform" example:"add"`
	Title       string `json:"title,omitempty" description:"Todo title (required for add)" example:"Buy groceries"`
	Description string `json:"description,omitempty" description:"Todo description" example:"Buy milk, bread, and eggs"`
	ID          int    `json:"id,omitempty" description:"Todo ID (required for complete, delete, get)" example:"1"`
	Priority    string `json:"priority,omitempty" enum:"low,medium,high" description:"Todo priority" example:"medium"`
}

// Code returns the unique identifier for this intent
func (t *TodoIntent) Code() string {
	return "manage_todo"
}

// Description returns a human-readable description
func (t *TodoIntent) Description() string {
	return "Manage a todo list - add, list, complete, delete, or get specific todos"
}

// Parameters returns the parameter schema
func (t *TodoIntent) Parameters() interface{} {
	return TodoParams{}
}

// Handle executes the todo intent
func (t *TodoIntent) Handle(ctx context.Context, params map[string]interface{}) (*kattie.IntentResponse, error) {
	action, ok := params["action"].(string)
	if !ok || action == "" {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "action parameter is required",
		}, nil
	}

	switch action {
	case "add":
		return t.handleAdd(params)
	case "list":
		return t.handleList(params)
	case "complete":
		return t.handleComplete(params)
	case "delete":
		return t.handleDelete(params)
	case "get":
		return t.handleGet(params)
	default:
		return &kattie.IntentResponse{
			Success: false,
			Error:   fmt.Sprintf("unsupported action: %s", action),
		}, nil
	}
}

func (t *TodoIntent) handleAdd(params map[string]interface{}) (*kattie.IntentResponse, error) {
	title, ok := params["title"].(string)
	if !ok || title == "" {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "title parameter is required for add action",
		}, nil
	}

	description, _ := params["description"].(string)
	priority, _ := params["priority"].(string)
	if priority == "" {
		priority = "medium"
	}

	todo := &Todo{
		Title:       title,
		Description: description,
		Priority:    priority,
		CreatedAt:   time.Now(),
		Status:      "pending",
	}

	id := t.storage.Add(todo)

	return &kattie.IntentResponse{
		Success: true,
		Data:    todo,
		Message: fmt.Sprintf("Todo added successfully with ID %d: %s", id, title),
		Metadata: map[string]interface{}{
			"todo_id": id,
			"action":  "add",
		},
	}, nil
}

func (t *TodoIntent) handleList(params map[string]interface{}) (*kattie.IntentResponse, error) {
	todos := t.storage.List()

	if len(todos) == 0 {
		return &kattie.IntentResponse{
			Success: true,
			Data:    []Todo{},
			Message: "No todos found",
		}, nil
	}

	var message string
	if len(todos) == 1 {
		message = "Found 1 todo"
	} else {
		message = fmt.Sprintf("Found %d todos", len(todos))
	}

	return &kattie.IntentResponse{
		Success: true,
		Data:    todos,
		Message: message,
		Metadata: map[string]interface{}{
			"count":  len(todos),
			"action": "list",
		},
	}, nil
}

func (t *TodoIntent) handleComplete(params map[string]interface{}) (*kattie.IntentResponse, error) {
	id, ok := t.extractID(params)
	if !ok {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "id parameter is required for complete action",
		}, nil
	}

	todo, exists := t.storage.Get(id)
	if !exists {
		return &kattie.IntentResponse{
			Success: false,
			Error:   fmt.Sprintf("todo with ID %d not found", id),
		}, nil
	}

	if todo.Status == "completed" {
		return &kattie.IntentResponse{
			Success: true,
			Data:    todo,
			Message: fmt.Sprintf("Todo %d is already completed", id),
		}, nil
	}

	t.storage.Complete(id)
	todo.Status = "completed"
	todo.CompletedAt = time.Now()

	return &kattie.IntentResponse{
		Success: true,
		Data:    todo,
		Message: fmt.Sprintf("Todo %d completed: %s", id, todo.Title),
		Metadata: map[string]interface{}{
			"todo_id": id,
			"action":  "complete",
		},
	}, nil
}

func (t *TodoIntent) handleDelete(params map[string]interface{}) (*kattie.IntentResponse, error) {
	id, ok := t.extractID(params)
	if !ok {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "id parameter is required for delete action",
		}, nil
	}

	todo, exists := t.storage.Get(id)
	if !exists {
		return &kattie.IntentResponse{
			Success: false,
			Error:   fmt.Sprintf("todo with ID %d not found", id),
		}, nil
	}

	t.storage.Delete(id)

	return &kattie.IntentResponse{
		Success: true,
		Data:    todo,
		Message: fmt.Sprintf("Todo %d deleted: %s", id, todo.Title),
		Metadata: map[string]interface{}{
			"todo_id": id,
			"action":  "delete",
		},
	}, nil
}

func (t *TodoIntent) handleGet(params map[string]interface{}) (*kattie.IntentResponse, error) {
	id, ok := t.extractID(params)
	if !ok {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "id parameter is required for get action",
		}, nil
	}

	todo, exists := t.storage.Get(id)
	if !exists {
		return &kattie.IntentResponse{
			Success: false,
			Error:   fmt.Sprintf("todo with ID %d not found", id),
		}, nil
	}

	return &kattie.IntentResponse{
		Success: true,
		Data:    todo,
		Message: fmt.Sprintf("Todo %d: %s (Status: %s)", id, todo.Title, todo.Status),
		Metadata: map[string]interface{}{
			"todo_id": id,
			"action":  "get",
		},
	}, nil
}

func (t *TodoIntent) extractID(params map[string]interface{}) (int, bool) {
	if idVal, exists := params["id"]; exists {
		switch v := idVal.(type) {
		case int:
			return v, true
		case float64: // JSON unmarshalling might give us float64
			return int(v), true
		}
	}
	return 0, false
}

// Todo represents a todo item
type Todo struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

// TodoStorage provides in-memory storage for todos
type TodoStorage struct {
	todos  map[int]*Todo
	nextID int
	mu     sync.RWMutex
}

// NewTodoStorage creates a new todo storage
func NewTodoStorage() *TodoStorage {
	return &TodoStorage{
		todos:  make(map[int]*Todo),
		nextID: 1,
	}
}

// Add adds a new todo and returns its ID
func (ts *TodoStorage) Add(todo *Todo) int {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	todo.ID = ts.nextID
	ts.todos[ts.nextID] = todo
	ts.nextID++

	return todo.ID
}

// Get retrieves a todo by ID
func (ts *TodoStorage) Get(id int) (*Todo, bool) {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	todo, exists := ts.todos[id]
	return todo, exists
}

// List returns all todos
func (ts *TodoStorage) List() []*Todo {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	todos := make([]*Todo, 0, len(ts.todos))
	for _, todo := range ts.todos {
		todos = append(todos, todo)
	}

	return todos
}

// Complete marks a todo as completed
func (ts *TodoStorage) Complete(id int) bool {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if todo, exists := ts.todos[id]; exists {
		todo.Status = "completed"
		todo.CompletedAt = time.Now()
		return true
	}
	return false
}

// Delete removes a todo
func (ts *TodoStorage) Delete(id int) bool {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if _, exists := ts.todos[id]; exists {
		delete(ts.todos, id)
		return true
	}
	return false
}
