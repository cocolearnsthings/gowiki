// connects to a tcp server at localhost with the specified port. Forwards stdin to the server line by line
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"server/logging"
)

func forwardFromServer(conn io.Reader) {
	for connScanner := bufio.NewScanner(conn); connScanner.Scan(); {
		fmt.Printf("%s\n", connScanner.Text())
		if err := connScanner.Err(); err != nil {
			log.Fatalf("error reading: %v", err)
		}
	}
}

func readFromStdin(conn io.Writer) {
	for stdinScanner := bufio.NewScanner(os.Stdin); stdinScanner.Scan(); {
		log.Printf("sent: %s\n", stdinScanner.Text())
		if _, err := conn.Write(stdinScanner.Bytes()); err != nil {
			log.Fatalf("error writing to server: %s", err)
		}
		if _, err := conn.Write([]byte("\n")); err != nil { // we need to add the newline back in
			log.Fatalf("error writing: %v", err)
		}
		if err := stdinScanner.Err(); err != nil {
			log.Fatalf("error reading: %v", err)
		}
	}
}

func Writetcp() {
	logging.Setuplog("writetcp")

	address := flag.String("a", "127.0.0.1:8080", "address and port in <address>:<port> format")
	flag.Parse()

	conn, err := net.Dial("tcp", *address)
	if err != nil {
		log.Fatalf("error connecting to %s : %s", *address, err)
	}
	log.Printf("connected to %s", *address)

	defer conn.Close()
	go forwardFromServer(conn)
	readFromStdin(conn)
}
