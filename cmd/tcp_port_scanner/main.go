package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"
)

func makeTcpConnection(host, port string, timeout time.Duration) (net.Conn, error) {
	address := net.JoinHostPort(host, port)
	conn, err := net.DialTimeout("tcp4", address, timeout)
	if err!=nil {
		return nil, err
	}

	return conn, nil
}

func main() {
	for i := range 1024 {
		conn, err := makeTcpConnection("scanme.nmap.org", fmt.Sprintf("%d", i+1), 2 * time.Second)
		if err!=nil {
			log.Printf("Failed to make connection: %v", err)
			continue
		}
		fmt.Fprintf(conn, "GET / HTTP/1.0\r\n\r\n")
		status, err := bufio.NewReader(conn).ReadString('\n')
		if err!=nil {
			log.Fatalln(err.Error())
		}
		log.Println("Status", status)
	}
}
