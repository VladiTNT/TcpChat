package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Get addr
	var addr string
	fmt.Printf("Address: ")
	fmt.Scan(&addr)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Printf("Error dialing '%s': %v\n", addr, err)
		os.Exit(1)
	}
	defer conn.Close()

	sc := bufio.NewScanner(os.Stdin)
	rd := bufio.NewReader(conn)
	running := true

	// Read loop
	go func() {
		defer func() {
			running = false
			conn.Close()
		}()

		for running {
			msg, err := rd.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading: %v\n", err)
				break
			}

			fmt.Fprintf(os.Stdout, "%s", msg)
		}
	}()

	// Scan input
	for sc.Scan() && running {
		if _, err := fmt.Fprintf(conn, "%s\n", sc.Bytes()); err != nil {
			fmt.Printf("Error writing to server: %v\n", err)
			break
		}
	}
}
