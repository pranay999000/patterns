package main

import "fmt"

type Shape interface {
	Draw() string
}

type Circle struct {
	radius	float32
}

func (c *Circle) Draw() string {
	return fmt.Sprintf("Drawing Circle with radius: %.2f", c.radius)
}

type Rectangle struct {
	length	int
	breadth	int
}

func (r *Rectangle) Draw() string {
	return fmt.Sprintf("Drawing Rectangle with length: %d and breadth: %d", r.length, r.breadth)
}

type DrawShape struct {
	execute Shape
}

func (ds DrawShape) Draw() string {
	return ds.execute.Draw()
}

func main() {
	shape := &DrawShape{
		execute: &Circle{
			radius: 3.4,
		},
	}

	fmt.Println(shape.Draw())

	shape.execute = &Rectangle{
		length: 4,
		breadth: 5,
	}

	fmt.Println(shape.Draw())
}