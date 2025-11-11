package models

import "github.com/graphql-go/graphql"

var UserType = graphql.NewObject(graphql.ObjectConfig{
	Name: "User",
	Fields: graphql.Fields{
		"id":        &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
		"name":      &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"email":     &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"createdAt": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
	},
})

var PlaceType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Place",
	Fields: graphql.Fields{
		"id":        &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
		"name":      &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"type":      &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"address":   &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"rating":    &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
		"createdAt": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
	},
})

var DishType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Dish",
	Fields: graphql.Fields{
		"id":          &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
		"name":        &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"category":    &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"description": &graphql.Field{Type: graphql.String},
		"price":       &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
		"createdAt":   &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
	},
})

var CreateUserInputType = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "CreateUserInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"name":  &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"email": &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
	},
})

var CreatePlaceInputType = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "CreatePlaceInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"userID":  &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.ID)},
		"name":    &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"type":    &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"address": &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"rating":  &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.Float)},
	},
})

var CreateDishInputType = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "CreatePlaceInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"placeID":     &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.ID)},
		"name":        &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"category":    &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"description": &graphql.InputObjectFieldConfig{Type: graphql.String},
		"price":       &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.Float)},
	},
})
