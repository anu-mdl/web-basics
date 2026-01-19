package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"reflect"
)

type Product struct {
	Amount int `json:"amount"`
	Price  int `json:"price"`
}

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	input := `PUT apple 12
RETURN apple 3
BUY cart 0
;end
`

	conn.Write([]byte(input))

	var buf bytes.Buffer
	io.Copy(&buf, conn)

	var got map[string]Product
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		panic(err)
	}

	expected := map[string]Product{
		"apple":  {Amount: 90, Price: 20},
		"laptop": {Amount: 99, Price: 400},
		"orange": {Amount: 99, Price: 3},
	}

	if !reflect.DeepEqual(got, expected) {
		fmt.Println("test failed")
		fmt.Println("expected:", expected)
		fmt.Println("got:     ", got)
		return
	}

	fmt.Println("succes, yay!")
}
