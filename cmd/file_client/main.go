package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	os.MkdirAll("./requests", 0777)
	os.MkdirAll("./responses", 0777)
	reader := bufio.NewReader(os.Stdin)

	idx := strconv.FormatInt(time.Now().Unix(), 10)

	var request string

	fmt.Println("enter operation:")

	for {
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("unable to read: %v", err)
		}

		line = strings.TrimSpace(line)

		request += line + "\n"

		if line == ";end" {
			break
		}

	}

	fileName := "./requests/req_" + idx + ".txt"
	f, err := os.Create(fileName)
	if err != nil {
		log.Fatalf("unable to create req file: %v", err)
	}
	defer f.Close()

	_, err = f.WriteString(request)
	if err != nil {
		log.Fatalf("unable to write req file: %v", err)
	}

	fmt.Println("request saved: ", fileName)
}
