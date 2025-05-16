package main

type OBJECT interface{
	
	Load()
	
	Update()

	Draw()

	CheckCollision(target *character) 

}