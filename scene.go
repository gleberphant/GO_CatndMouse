package main

type SCENE interface {
	Setup()
	HandleEvents()
	UpdateScene()
	DrawScene()
	EndScene()

	Run()
}
