package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

func main() {
	//-----------Inputs-----------
	var ip, user, pass string
	fmt.Print("IP: ")
	fmt.Scanln(&ip)
	fmt.Print("User: ")
	fmt.Scanln(&user)
	fmt.Print("Password: ")
	fmt.Scanln(&pass)
	//----------Config-------------
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(pass),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}

	address := net.JoinHostPort(ip, "22")
	client, err := ssh.Dial("tcp", address, config)

	if err != nil {
		fmt.Println("Cannot Connect:", err)
		return
	}
	defer client.Close()

	fmt.Println("Connected to", ip)
	reader := bufio.NewReader(os.Stdin)
	for {

		fmt.Print("Command: ")
		cmd, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		cmd = strings.TrimSpace(cmd)
		if cmd == "exit" {
			break
		}
		if cmd == "" {
			continue
		}
		session, err := client.NewSession()
		if err != nil {
			fmt.Println("Cannot create a session:", err)
			continue
		}

		output, err := session.CombinedOutput(cmd)
		session.Close()
		fmt.Println(string(output))

		if err != nil {
			fmt.Println("Command error:", err)
		}
	}
}
