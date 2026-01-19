package main

import (
	"bufio"
	"encoding/json"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
)

type Product struct {
	Amount int `json:"amount"`
	Price  int `json:"price"`
}

var catalog = map[string]Product{
	"apple":  {Amount: 99, Price: 20},
	"laptop": {Amount: 99, Price: 400},
	"orange": {Amount: 99, Price: 3},
}

var mu sync.Mutex

func processRequest(method, product string, amount int, cart map[string]Product) {
	mu.Lock()
	defer mu.Unlock()

	switch method {
	case "PUT":
		p := cart[product]
		p.Amount += amount
		cart[product] = p
	case "RETURN":
		p := cart[product]
		p.Amount -= amount
		cart[product] = p
	case "BUY":
		for key, value := range cart {
			p, ok := catalog[key]
			if p.Amount < value.Amount {
				log.Printf("product is ouf stock: %s", key)
				continue
			}
			if value.Amount > 0 && ok {
				p.Amount -= value.Amount
				catalog[key] = p
			} else {
				log.Printf("invalid operation: %s %v", key, value)
			}
		}
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	var cart = map[string]Product{}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("unable to read: %v", err)
			return
		}

		line = strings.TrimSpace(line)

		if line == ";end" {
			cart = map[string]Product{}
			responseData, err := json.MarshalIndent(catalog, "", "  ")
			if err != nil {
				log.Fatalf("error marshaling catalog: %v", err)
			}

			conn.Write([]byte(responseData))
			return
		}

		parts := strings.Fields(line)

		if len(parts) != 3 {
			log.Printf("invalid command format: %q", line)
			continue
		}

		method := parts[0]
		item := parts[1]
		amount, err := strconv.Atoi(parts[2])
		if err != nil {
			log.Printf("invalid amount: %s", parts[2])
			continue
		}

		processRequest(method, item, amount, cart)

	}
}

func main() {
	socket, err := net.Listen("tcp", "0.0.0.0:8080")
	if err != nil {
		log.Fatalf("unagle to open the socket: %v", err)
	}

	defer socket.Close()

	for {
		conn, err := socket.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}

		go handleConnection(conn)
	}
}
