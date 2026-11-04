package sqltemplate_test

import (
	"fmt"
	"github.com/marcuoli/go-sqltemplate"
)

func ExampleReference_Annotate() {
	query, err := sqltemplate.Render("item", "SELECT ID AS ID FROM {{.Table}} WHERE ID = :id", struct{ Table sqltemplate.Fragment }{Table: "ITEMS"})
	if err != nil {
		panic(err)
	}
	reference, err := sqltemplate.NewReference("sample", "inventory", "item", 1)
	if err != nil {
		panic(err)
	}
	statement, err := reference.Annotate(query)
	if err != nil {
		panic(err)
	}
	fmt.Println(statement)
	// Output: SELECT /* sample:inventory:item:1 */ ID AS ID FROM ITEMS WHERE ID = :id
}
