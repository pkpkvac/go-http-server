package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	defer l.Close()
	for {
		// Wait for a connection.
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}
		// Handle the connection in a new goroutine.
		// The loop then returns to accepting, so that
		// multiple connections may be served concurrently.
		go func(c net.Conn) {

			defer c.Close()

			reader := bufio.NewReader(c)

			str, errRs := reader.ReadString('\n')

			if errRs != nil {
				log.Print(errRs)
				return
			}

			reqLine := strings.Fields(str)

			if len(reqLine) == 3 && reqLine[1] == "/" {
				// ensure you have exactly 3 fields (METHOD, PATH, VERSION)

				_, err := c.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))

				if err != nil {
					log.Print(err)
					return
				}

			} else {

				_, err := c.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))

				if err != nil {
					log.Print(err)
					return
				}
			}

		}(conn)
	}
}
