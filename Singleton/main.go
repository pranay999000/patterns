package main

import (
	"fmt"
	"sync"
)

type Instance struct {
	initialization		string
}

var (
	instance	*Instance
	once		sync.Once
)

func GetInstance(initialization string) *Instance {
	once.Do(func() {
		instance = &Instance{
			initialization: initialization,
		}
	})

	return instance
}

func main() {
	instanceOnce := GetInstance("original")
	instanceTwice := GetInstance("duplicate")

	fmt.Println(instanceOnce.initialization)
	fmt.Println(instanceTwice.initialization)
}