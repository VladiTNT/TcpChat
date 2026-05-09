package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

type Client struct {
	Conn  net.Conn
	Alive bool

	InBox  chan string
	OutBox chan string
}

func NewClient(conn net.Conn) *Client {
	return &Client{
		Conn:  conn,
		Alive: true,

		InBox:  make(chan string, 10),
		OutBox: make(chan string, 10),
	}
}

func (c *Client) StartReader() {
	go func() {
		defer func() {
			c.Alive = false
			c.Conn.Close()
		}()

		rd := bufio.NewReader(c.Conn)

		for c.Alive {
			str, err := rd.ReadString('\n')
			if err != nil {
				fmt.Printf("Error reading: %v\n", err)
				break
			}

			c.InBox <- str
		}
	}()
}

func (c *Client) StartWriter() {
	go func() {
		defer func() {
			c.Alive = false
			c.Conn.Close()
		}()

		wr := bufio.NewWriter(c.Conn)
		ticker := time.NewTicker(10 * time.Millisecond)

		for c.Alive {
			// Tick
			<-ticker.C
			// Get all messages
			for _, str := range Drain(c.OutBox) {
				_, err := wr.WriteString(str)
				if err != nil {
					fmt.Printf("Error writing to buffer: %v\n", err)
					break
				}
			}
			// Flush messages
			if err := wr.Flush(); err != nil {
				fmt.Printf("Error flushing buffer: %v\n", err)
				break
			}
		}
	}()
}
