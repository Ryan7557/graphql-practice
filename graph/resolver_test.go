package graph

import (
	"context"
	"math/rand"
	"testing"

	"github.com/Ryan7557/graphql-practice/graph/model"
	"github.com/Ryan7557/graphql-practice/models"
	"github.com/stretchr/testify/assert"
)

func TestCreateTodo(t *testing.T) {

	store := models.NewTodoStore()
	resolver := &Resolver{TodoStore: store}

	input := model.NewTodo{Text: "Test Todo"}

	todo, err := resolver.Mutation().CreateTodo(context.Background(), input)

	assert.NoError(t, err)
	assert.Equal(t, "Test Todo", todo.Text)
	assert.False(t, todo.Done)
	assert.NotEmpty(t, todo.ID)

}

func TestCreateTodo_Validation_Errors(t *testing.T) {
	store := models.NewTodoStore()
	resolver := &Resolver{TodoStore: store}

	input := model.NewTodo{Text: ""}
	todo, err := resolver.Mutation().CreateTodo(context.Background(), input)

	assert.Nil(t, todo)
	assert.Error(t, err)
	assert.Equal(t, "validation failed for text: text cannot be empty", err.Error())

	input = model.NewTodo{Text: generateString(256)}
	todo, err = resolver.Mutation().CreateTodo(context.Background(), input)

	assert.Nil(t, todo)
	assert.Error(t, err)
	assert.Equal(t, "validation failed for text: text cannot exceed 255 characters", err.Error())

}

func TestUpdateTodo(t *testing.T) {
	store := models.NewTodoStore()
	resolver := &Resolver{TodoStore: store}

	updatedText := "Updated Todo"
	updatedDone := true

	existingTodo := store.Create("Original Todo")

	input := model.UpdateTodo{
		Text: &updatedText,
		Done: &updatedDone,
	}

	todo, err := resolver.Mutation().UpdateTodo(context.Background(), existingTodo.ID, input)

	assert.NoError(t, err)
	assert.Equal(t, existingTodo.ID, todo.ID)
	assert.Equal(t, updatedText, todo.Text)
	assert.True(t, todo.Done)

}

func TestDeleteTodo(t *testing.T) {
	store := models.NewTodoStore()
	resolver := &Resolver{TodoStore: store}

	existingTodo := store.Create("Todo to delete")

	deleted, err := resolver.Mutation().DeleteTodo(context.Background(), existingTodo.ID)

	assert.NoError(t, err)
	assert.True(t, deleted)
	assert.Nil(t, store.GetByID(existingTodo.ID))
}

func TestToggleTodo(t *testing.T) {
	store := models.NewTodoStore()
	resolver := &Resolver{TodoStore: store}

	existingTodo := store.Create("Todo to toggle")

	todo, err := resolver.Mutation().ToggleTodo(context.Background(), existingTodo.ID)

	assert.NoError(t, err)
	assert.Equal(t, existingTodo.ID, todo.ID)
	assert.True(t, todo.Done)
}

func TestGetTodos(t *testing.T) {
	store := models.NewTodoStore()

	resolver := &Resolver{TodoStore: store}

	store.Create("Todo 1")
	store.Create("Todo 2")

	todos, err := resolver.Query().Todos(context.Background())
	assert.NoError(t, err)

	assert.Len(t, todos, 2)
}

func TestGetTodo(t *testing.T) {
	store := models.NewTodoStore()
	resolver := &Resolver{TodoStore: store}

	existingTodo := store.Create("Todo to find")

	todo, err := resolver.Query().Todo(context.Background(), existingTodo.ID)

	assert.NoError(t, err)
	assert.Equal(t, existingTodo.ID, todo.ID)
	assert.Equal(t, "Todo to find", todo.Text)
}

func TestTodosByStatus(t *testing.T) {
	store := models.NewTodoStore()
	resolver := &Resolver{TodoStore: store}

	completedTodo := store.Create("Completed")
	store.Toggle(completedTodo.ID)

	incompleteTodo := store.Create("Not completed")

	completedTodos, err := resolver.Query().TodosByStatus(context.Background(), true)
	assert.NoError(t, err)
	assert.Len(t, completedTodos, 1)
	assert.Equal(t, completedTodo.ID, completedTodos[0].ID)

	incompleteTodos, err := resolver.Query().TodosByStatus(context.Background(), false)
	assert.NoError(t, err)
	assert.Len(t, incompleteTodos, 1)
	assert.Equal(t, incompleteTodo.ID, incompleteTodos[0].ID)
}

func generateString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = 'a' + byte(rand.Intn(26))
	}
	return string(b)
}
