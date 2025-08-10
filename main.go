package main

import (
	"fmt"
	"github.com/google/uuid"
	"io"
	"log"
	"net"
)

type Backend struct {
	Host string
	Port int
}

func (b *Backend) String() string {
	return fmt.Sprintf("%s:%d", b.Host, b.Port)
}

type LB struct {
	backends []*Backend
	strategy BalancingStrategy
}

type IncomingReq struct {
	srcConn net.Conn
	id      string
}

var lb *LB

func (lb *LB) proxy(req IncomingReq) {
	backend := lb.strategy.GetNextBackend(req)
	log.Printf("in: %s, out: %s", req.id, backend.String())

	backendConn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", backend.Host, backend.Port))
	if err != nil {
		log.Fatal(err)
	}

	// server -> client
	go io.Copy(backendConn, req.srcConn)
	// connection = socket = (server A ip + server A port + server B ip + server B port)
	// client -> server
	go io.Copy(req.srcConn, backendConn)
}

func (lb *LB) Run() {
	listener, err := net.Listen("tcp", ":3000")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	log.Println("Listening on port 3000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go lb.proxy(IncomingReq{
			srcConn: conn,
			id:      uuid.NewString(),
		})
	}
}

func InitLB() {
	backends := []*Backend{
		&Backend{
			Host: "localhost",
			Port: 8081,
		},
		&Backend{
			Host: "localhost",
			Port: 8082,
		},
		&Backend{
			Host: "localhost",
			Port: 8083,
		},
	}

	for _, backend := range backends {
		go func() {
			listener, _ := net.Listen("tcp", fmt.Sprintf(":%d", backend.Port))
			conn, _ := listener.Accept()
			conn.Close()
			//conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\nHello, world\r\n"))
		}()
	}
	lb = &LB{
		backends: backends,
		strategy: NewRRBalancingStrategy(backends),
	}
}

func main() {
	InitLB()
	lb.Run()
}
