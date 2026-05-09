package main

import (
	"context"
	"errors"
	"fmt"
	"net"
)

type Server struct {
	Ln net.Listener

	ConnChan chan net.Conn
	Clients  []*Client
}

func NewServer() *Server {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}

	return &Server{
		Ln: ln,

		ConnChan: make(chan net.Conn, 10),
	}
}

func (s *Server) Run(ctx context.Context) error {
	fmt.Printf("TCP server started on port '%s'\n", s.Ln.Addr().String())

	// Accept loop
	go func() {
		for {
			conn, err := s.Ln.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					fmt.Println("Listener closed.")
					break
				}

				fmt.Printf("Error accepting conn: %v\n", err)
				continue
			}

			s.ConnChan <- conn
		}
	}()

	// Update loop
	go s.UpdateLoop()

	<-ctx.Done()
	fmt.Println("Context canceled, shutting down...")

	// Close listener
	if err := s.Ln.Close(); err != nil {
		return err
	}

	fmt.Println("Server exiting...")

	return nil
}
