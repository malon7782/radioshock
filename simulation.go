package main

func NewWorld() *World {
	return &World{}
}

func (w *World) NextDay() { w.Day += 1 }
