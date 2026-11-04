package main

import (
	"fmt"
	"github.com/marcuoli/go-sqltemplate/reference"
	"github.com/marcuoli/go-sqltemplate/render"
)

func main() {
	query, err := render.Render("item", "SELECT ID AS ID FROM {{.Table}} WHERE ID = :id", struct{ Table render.Fragment }{Table: "ITEMS"})
	if err != nil {
		panic(err)
	}
	identity, err := reference.NewReference("sample", "inventory", "item", 1)
	if err != nil {
		panic(err)
	}
	statement, err := identity.Annotate(query)
	if err != nil {
		panic(err)
	}
	fmt.Println(statement)
}
