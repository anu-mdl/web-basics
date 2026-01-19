package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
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

func processRequest(method, product string, amount int) {
	var cart = map[string]Product{}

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
				log.Printf("product is out ouf stock: %s", key)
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

func writeResponse(resIdx string) {
	os.MkdirAll("./responses", 0777)
	data, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		log.Fatalf("error marshaling catalog: %v", err)
	}
	err = os.WriteFile("./responses/res_"+resIdx, data, 0644)
	if err != nil {
		log.Fatalf("error writing response file: %v", err)
	}
}

func main() {
	os.MkdirAll("./requests", 0777)
	fmt.Println("Server started")

	for {
		files, err := os.ReadDir("./requests")
		if err != nil {
			log.Fatal(err)
		}
		if len(files) == 0 {
			time.Sleep(500 * time.Millisecond)
			continue
		}

		sort.Slice(files, func(i, j int) bool {
			return files[i].Name() < files[j].Name()
		})

		fileToRead := "./requests/" + files[0].Name()
		f, err := os.Open(fileToRead)
		if err != nil {
			log.Printf("error opening %s: %v", fileToRead, err)
			continue
		}

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			if line == ";end" {
				break
			}
			parts := strings.Split(line, " ")
			if len(parts) != 3 {
				log.Printf("invalid format: %s", line)
				continue
			}
			method := parts[0]
			product := parts[1]
			amount, err := strconv.Atoi(parts[2])
			if err != nil {
				log.Printf("invalid amount: %s", parts[2])
				continue
			}
			processRequest(method, product, amount)
			fmt.Println("processed:", line)
		}
		f.Close()

		resIdx := strings.Split(files[0].Name(), "_")[1]
		writeResponse(resIdx)
		os.Remove(fileToRead)
		fmt.Println("finished: ", files[0].Name())
	}
}
