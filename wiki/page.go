package wiki

import (
	"os"
)

const dataDir = "data/"

type Page struct {
	Title string
	Body  []byte
	// byte is alias for uint8, [] is a slice, which 'describes a section of an array' but works similar to a dynamic array of an existing array (usually arrays have fixed size)
	// changing elements of a slice will modify the underlying array
	// appending or copying a slice will create a new underlying array
}

// this is a method. A method is a function with a special receiver argument.
// Here, it is (p *Page) with p being the receiver and *Page being the type
// a receiver is like a OOP 'this' or 'self' - it is the instance the method is called on
// the receiver appears in its own argument list between the func keyword and the method name
//
// methods with pointer receivers take either a value or a pointer as the receiver when they are called
// all methods on a given type should have either value or pointer receivers, but not a mixture of both.
func (p *Page) Save() error {
	filename := fileName(p.Title)
	return os.WriteFile(filename, p.Body, 0600)
}

func LoadPage(title string) (*Page, error) {
	filename := fileName(title)
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}

func fileName(title string) string {
	return dataDir + "/" + title + ".txt"
}
