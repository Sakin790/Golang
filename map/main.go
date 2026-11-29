package main

import "fmt"

func main(){

	fmt.Println("Learning map in golang")

	score:= make(map[string]int)
	score["rafi"] =21

	fmt.Println(score)	
}
