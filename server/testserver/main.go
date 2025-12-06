package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"server/logging"
	"strings"
)

func echoUpper(w io.Writer, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Fprintf(w, "%s\n", strings.ToUpper(line))
	}
	if err := scanner.Err(); err != nil {
		log.Printf("error: %s", err)
	}
}

func main() {
	logging.Setuplog("server")
	port := 8080

	// ListenTCP creates a TCP listener accepting connections on the given address.
	// TCPAddr represents the address of a TCP end point; it has an IP, Port, and Zone, all of which are optional.
	// Zone only matters for IPv6; we'll ignore it for now.
	// If we omit the IP, it means we are listening on all available IP addresses; if we omit the Port, it means we are listening on a random port.
	// We want to listen on a port specified by the user on the command-line.
	// see https://golang.org/pkg/net/#ListenTCP and https://golang.org/pkg/net/#Dial for details.
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{Port: port})
	if err != nil {
		panic(err)
	}
	defer listener.Close() // close the listener when we exit main()
	log.Printf("listening at localhost: %s", listener.Addr())
	for { // loop forever, accepting connections one at a time

		// Accept() blocks until a connection is made, then returns a Conn representing the connection.
		conn, err := listener.Accept()
		if err != nil {
			panic(err)
		}
		go echoUpper(conn, conn) // spawn a goroutine to handle the connection
	}
}
