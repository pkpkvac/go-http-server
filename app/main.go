package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	dir := flag.String("directory", "", "opens a directory using --directory flag")
	flag.Parse()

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

			for {
				str, errRs := reader.ReadString('\n')

				if errRs != nil {
					log.Print(errRs)
					return
				}

				reqLine := strings.Fields(str)

				if len(reqLine) == 3 && strings.HasPrefix(reqLine[1], "/") {

					httpMethod := reqLine[0]
					reqTarget := reqLine[1]

					userAgent := ""
					acceptEncoding := []string{}
					contentLength := ""

					for {
						line, err := reader.ReadString('\n')
						if err != nil {
							log.Print(err)
							return
						}

						agent, found := strings.CutPrefix(line, "User-Agent: ")
						aE, foundEncoding := strings.CutPrefix(line, "Accept-Encoding: ")
						cl, foundCL := strings.CutPrefix(line, "Content-Length: ")

						if foundCL {
							contentLength = strings.TrimSpace(cl)
						}

						if foundEncoding {
							encodings := strings.Split(strings.TrimSpace(aE), ",")
							for i, enc := range encodings {
								encodings[i] = strings.TrimSpace(enc)
							}
							acceptEncoding = encodings
						}

						if found {
							userAgent = strings.TrimSpace(agent)
							// break
						}

						if strings.TrimSpace(line) == "" {
							break
						}
					}

					switch httpMethod {

					case "POST":

						// create a file
						if strings.HasPrefix(reqTarget, "/files/") {

							if contentLength == "" {
								return
							}

							f, _ := strings.CutPrefix(reqTarget, "/files/")

							// absolute path, not relative to project!
							fp := filepath.Join(*dir, f)

							byteLen, errC := strconv.Atoi(contentLength)

							if errC != nil {
								log.Print(errC)
								return
							}

							buff := make([]byte, byteLen)

							_, errR := io.ReadFull(reader, buff)
							if errR != nil {
								log.Print(errR)
								return
							}

							errW := os.WriteFile(fp, buff, 0666)

							if errW != nil {
								log.Print(errW)
								return
							}

							if _, err := writeResponse(c, "HTTP/1.1 201 Created\r\n\r\n"); err != nil {
								log.Print(err)
							}
							// return

						}

					case "GET":

						// finding User-Agent

						if strings.HasPrefix(reqTarget, "/user-agent") {
							if _, err := writeResponse(c, fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(userAgent), userAgent)); err != nil {
								log.Print(err)
							}
							continue
						}

						// This is the 'GET' file route
						if strings.HasPrefix(reqTarget, "/files/") {
							f, _ := strings.CutPrefix(reqTarget, "/files/")

							// absolute path, not relative to project!
							fp := filepath.Join(*dir, f)

							file, err := os.ReadFile(fp)
							if err != nil {

								if os.IsNotExist(err) {

									if _, err := writeResponse(c, "HTTP/1.1 404 Not Found\r\n\r\n"); err != nil {
										log.Print(err)
										return
									}
									// return
								} else {

									if _, err := writeResponse(c, "HTTP/1.1 404 Not Found\r\n\r\n"); err != nil {
										log.Print(err)
										return
									}

								}

							}

							if _, err := writeResponse(c, fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n%s", len(file), string(file))); err != nil {
								log.Print(err)
							}
							// return
							continue

						}

						if strings.HasPrefix(reqTarget, "/echo/") {
							echo, _ := strings.CutPrefix(reqTarget, "/echo/")
							hasGzip := false

							for _, enc := range acceptEncoding {
								if strings.TrimSpace(enc) == "gzip" {
									hasGzip = true
									break
								}
							}

							switch hasGzip {
							case true:

								// use gzip to send the body back
								var buf bytes.Buffer
								zw := gzip.NewWriter(&buf)
								_, err := zw.Write([]byte(echo))
								if err != nil {
									log.Print(err)
									return
								}
								zw.Close()

								// if _, err := writeResponse(c, fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Encoding: gzip\r\nContent-Length: %d\r\n\r\n%s", len(buf.Bytes()), buf.Bytes())); err != nil {
								if _, err := writeResponseByBytes(c, fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Encoding: gzip\r\nContent-Length: %d\r\n\r\n", len(buf.Bytes())), buf.Bytes()); err != nil {
									log.Print(err)
									return
								}
								continue

							default:
								if _, err := writeResponse(c, fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", len(echo), echo)); err != nil {
									log.Print(err)
								}
								// return
								continue
							}
						}

						switch reqTarget {

						case "/":
							if _, err := writeResponse(c, "HTTP/1.1 200 OK\r\n\r\n"); err != nil {
								log.Print(err)
								continue
							}

						default:
							if _, err := writeResponse(c, "HTTP/1.1 404 Not Found\r\n\r\n"); err != nil {
								log.Print(err)
								continue
							}

						}
					default:
						if _, err := writeResponse(c, "HTTP/1.1 404 Not Found\r\n\r\n"); err != nil {
							log.Print(err)
							continue
						}
					}

				} else {
					if _, err := writeResponse(c, "HTTP/1.1 404 Not Found\r\n\r\n"); err != nil {
						log.Print(err)
						return
					}
					continue
				}
			}
		}(conn)
	}
}

func writeResponse(c net.Conn, s string) (numBytes int, err error) {
	return c.Write([]byte(s))

}

func writeResponseByBytes(c net.Conn, headers string, body []byte) (numBytes int, err error) {

	n1, err := c.Write([]byte(headers))
	if err != nil {
		return n1, err
	}
	n2, err := c.Write(body)
	return n1 + n2, err
}
