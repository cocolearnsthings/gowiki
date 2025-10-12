package main

import (
	"fmt";
	"gowiki/wiki"
)

func main() {
	p1 := wiki.Page{Title: "TestPage", Body: []byte("This is a new Page.")}
	p1.Save() // we can also do &p1.save() as Go will convert the value to a pointer automatically
	p2, _ := wiki.LoadPage("TestPage")
	fmt.Println(string(p2.Body))
}
