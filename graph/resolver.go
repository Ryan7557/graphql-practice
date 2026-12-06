package graph

import "github.com/Ryan7557/graphql-practice/models"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct{
	TodoStore *models.TodoStore
}
