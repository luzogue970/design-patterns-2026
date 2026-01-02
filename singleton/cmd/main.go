package main

import (
	"fmt"
	"singleton/singleton"
)

type Bdd struct {
	GetAllTable func() []string
}

func main() {
	// sans singleton

	bdd1 := Bdd{getAllTable}
	bdd1.GetAllTable()
	fmt.Println(bdd1.GetAllTable())

	// possibilité de créer 2 instance de ma bdd donc problème

	bdd2 := Bdd{getAllTable}
	fmt.Println(bdd2.GetAllTable())

	fmt.Println(&bdd1 == &bdd2) // false

	// Avec singleton

	db1 := singleton.GetInstance()
	db2 := singleton.GetInstance()
	fmt.Println(db1.GetAllTable())
	fmt.Println(db2.GetAllTable())

	fmt.Println(db1 == db2) // true

	// ici c'est impossible de créer 2 instance de ma bdd
}

func getAllTable() []string {
	return []string{"toto", "toto2"}
}
