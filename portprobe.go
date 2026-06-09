package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var wellKnownPorts = map[int]string{
	21:    "FTP",
	22:    "SSH",
	23:    "Telnet",
	25:    "SMTP",
	53:    "DNS",
	80:    "HTTP",
	110:   "POP3",
	111:   "RPCBind",
	135:   "MSRPC",
	139:   "NetBIOS",
	143:   "IMAP",
	443:   "HTTPS",
	445:   "SMB",
	993:   "IMAPS",
	995:   "POP3S",
	1433:  "MSSQL",
	1521:  "Oracle",
	2049:  "NFS",
	3306:  "MySQL",
	3389:  "RDP",
	5432:  "PostgreSQL",
	5900:  "VNC",
	6379:  "Redis",
	8080:  "HTTP-Alt",
	8443:  "HTTPS-Alt",
	9090:  "Prometheus",
	27017: "MongoDB",
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <IP> <startPort-endPort>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s 192.168.1.1 1-1024\n", os.Args[0])
		os.Exit(1)
	}

	ip := os.Args[1]
	parts := strings.Split(os.Args[2], "-")
	if len(parts) != 2 {
		fmt.Fprintln(os.Stderr, "Port range must be in format: startPort-endPort")
		os.Exit(1)
	}

	startPort, err := strconv.Atoi(parts[0])
	if err != nil || startPort < 1 || startPort > 65535 {
		fmt.Fprintln(os.Stderr, "Invalid start port")
		os.Exit(1)
	}

	endPort, err := strconv.Atoi(parts[1])
	if err != nil || endPort < 1 || endPort > 65535 {
		fmt.Fprintln(os.Stderr, "Invalid end port")
		os.Exit(1)
	}

	if startPort > endPort {
		fmt.Fprintln(os.Stderr, "Start port must be <= end port")
		os.Exit(1)
	}

	fmt.Printf("Scanning %s ports %d-%d...\n\n", ip, startPort, endPort)

	var wg sync.WaitGroup
	for port := startPort; port <= endPort; port++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			addr := fmt.Sprintf("%s:%d", ip, p)
			conn, err := net.DialTimeout("tcp", addr, 1*time.Second)
			if err != nil {
				return
			}
			conn.Close()
			service := wellKnownPorts[p]
			if service == "" {
				service = "unknown"
			}
			fmt.Printf("%-6d open    %s\n", p, service)
		}(port)
	}
	wg.Wait()

	fmt.Println("\nScan complete.")
}
