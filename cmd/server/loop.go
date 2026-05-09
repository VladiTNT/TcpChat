package main

import (
	"fmt"
	"slices"
	"time"
)

func (s *Server) UpdateLoop() {
	ticker := time.NewTicker(10 * time.Millisecond)

	for {
		// Tick
		<-ticker.C

		// Append new connections
		for _, conn := range Drain(s.ConnChan) {
			client := NewClient(conn)
			client.StartReader()
			client.StartWriter()
			s.Clients = append(s.Clients, client)
			fmt.Printf("New connection at '%s'.\n", conn.RemoteAddr().String())
		}

		// Delete inactive clients
		s.Clients = slices.DeleteFunc(s.Clients, func(c *Client) bool {
			if c.Alive {
				return false
			} else {
				c.Alive = false
				c.Conn.Close()
				return true
			}
		})

		// Broadcasting
		//
		// for every client
		for i, client := range s.Clients {
			// get the messages that it has sent
			for _, msg := range Drain(client.InBox) {
				// pass them to all the clients
				for j, cClient := range s.Clients {
					if i != j {
						cClient.OutBox <- msg
					}
				}
			}
		}
	}
}
