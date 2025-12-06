package logging

import (
	"log"
)

func Setuplog(name string) {
	log.SetPrefix(name + "\t")
}
