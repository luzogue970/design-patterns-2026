package singleton

import "sync"

type Bdd struct {
	GetAllTable func() []string
}

var (
	instance *Bdd
	once     sync.Once
)

func GetInstance() *Bdd {
	once.Do(func() {
		instance = &Bdd{
			GetAllTable: getAllTable,
		}
	})
	return instance
}

func getAllTable() []string {
	return []string{"toto", "toto2"}
}
