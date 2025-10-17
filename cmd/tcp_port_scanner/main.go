package main

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	"time"
)

type ScanResult struct {
	Port int
	Status string
}

type ScanError struct {
	Port int
	Err  error 
}

func makeTcpConnection(host, port string, timeout time.Duration) (net.Conn, error) {
	address := net.JoinHostPort(host, port)
	conn, err := net.DialTimeout("tcp4", address, timeout)
	if err!=nil {
		return nil, err
	}

	return conn, nil
}

func worker(jobs chan int, results chan ScanResult, errs chan ScanError) {
	for port := range jobs {
		conn, err := makeTcpConnection("scanme.nmap.org", fmt.Sprintf("%d", port), 2 * time.Second)
		if err!=nil {
			errs <- ScanError{
				Port: port,
				Err: err,
			}
			continue
		}
		defer conn.Close()

		fmt.Fprintf(conn, "GET / HTTP/1.0\r\n\r\n")
		status, err := bufio.NewReader(conn).ReadString('\n')
		if err!=nil {
			errs <- ScanError{
				Port: port,
				Err: err,
			}
			continue
		}

		results <- ScanResult {
			Port: port,
			Status: status,
		} 
	}
}

func main() {
	const NUM_WORKERS = 100
	const NUM_PORTS = 1024 

	jobs := make(chan int, NUM_PORTS)
	results := make(chan ScanResult, NUM_PORTS)
	errs := make(chan ScanError, NUM_PORTS)

	var wg sync.WaitGroup 

	for range NUM_WORKERS {
		wg.Go(func() {
			worker(jobs, results, errs)
		})
	}

	go func() {
		for i := range NUM_PORTS {
			jobs <- i
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
		close(errs)
	}()

	openPorts, closedPorts := 0, 0

	for results != nil || errs != nil {
		select {
		case result, ok := <- results:
			if !ok {
				results = nil
				continue
			}
			openPorts ++
			fmt.Printf("Successfully scanned port %d with result: %s\n", result.Port, result.Status)
		case err, ok := <- errs:
			if !ok {
				errs = nil
				continue
			}
			closedPorts++
			fmt.Printf("Failed to scan port %d with error: %v\n", err.Port, err.Err)
		}
	}

	fmt.Printf("Open ports count: %d, closed ports count: %d\n", openPorts, closedPorts)

}
