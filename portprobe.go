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

// well-known port to service name mapping
var services = map[int]string{
	20: "ftp-data", 21: "ftp", 22: "ssh", 23: "telnet", 25: "smtp",
	53: "dns", 67: "dhcp", 68: "dhcp", 69: "tftp", 80: "http",
	110: "pop3", 111: "rpcbind", 119: "nntp", 123: "ntp", 135: "msrpc",
	139: "netbios-ssn", 143: "imap", 161: "snmp", 162: "snmptrap",
	389: "ldap", 443: "https", 445: "microsoft-ds", 465: "smtps",
	514: "syslog", 515: "printer", 587: "submission", 631: "ipp",
	636: "ldaps", 993: "imaps", 995: "pop3s", 1080: "socks",
	1433: "mssql", 1434: "mssql-udp", 1521: "oracle", 2049: "nfs",
	3306: "mysql", 3389: "rdp", 5432: "postgresql", 5672: "amqp",
	5900: "vnc", 6379: "redis", 6380: "redis", 8080: "http-proxy",
	8443: "https-alt", 8888: "http-alt", 9090: "zeus-admin",
	9200: "elasticsearch", 9300: "elasticsearch", 11211: "memcached",
	15672: "rabbitmq-mgmt", 27017: "mongodb", 27018: "mongodb",
	28017: "mongodb-web", 2379: "etcd", 2380: "etcd",
}

func serviceName(port int) string {
	if name, ok := services[port]; ok {
		return name
	}
	return "unknown"
}

func scanPort(ip string, port int, timeout time.Duration) bool {
	addr := fmt.Sprintf("%s:%d", ip, port)
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <ip> <startPort-endPort>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s 192.168.1.1 1-1024\n", os.Args[0])
		os.Exit(1)
	}

	ip := os.Args[1]
	rangeStr := os.Args[2]

	parts := strings.Split(rangeStr, "-")
	if len(parts) != 2 {
		fmt.Fprintf(os.Stderr, "Invalid port range: %s (expected format: start-end)\n", rangeStr)
		os.Exit(1)
	}

	startPort, err := strconv.Atoi(parts[0])
	if err != nil || startPort < 1 || startPort > 65535 {
		fmt.Fprintf(os.Stderr, "Invalid start port: %s\n", parts[0])
		os.Exit(1)
	}
	endPort, err := strconv.Atoi(parts[1])
	if err != nil || endPort < 1 || endPort > 65535 || endPort < startPort {
		fmt.Fprintf(os.Stderr, "Invalid end port: %s\n", parts[1])
		os.Exit(1)
	}

	fmt.Printf("Scanning %s ports %d-%d ...\n\n", ip, startPort, endPort)

	var wg sync.WaitGroup
	var mu sync.Mutex
	var openPorts []int

	timeout := 500 * time.Millisecond

	for port := startPort; port <= endPort; port++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			if scanPort(ip, p, timeout) {
				mu.Lock()
				openPorts = append(openPorts, p)
				mu.Unlock()
			}
		}(port)
	}

	wg.Wait()

	if len(openPorts) == 0 {
		fmt.Println("No open ports found.")
		return
	}

	// sort results
	for i := 0; i < len(openPorts)-1; i++ {
		for j := i + 1; j < len(openPorts); j++ {
			if openPorts[i] > openPorts[j] {
				openPorts[i], openPorts[j] = openPorts[j], openPorts[i]
			}
		}
	}

	fmt.Printf("%-8s %-20s\n", "PORT", "SERVICE")
	fmt.Println(strings.Repeat("-", 28))
	for _, p := range openPorts {
		fmt.Printf("%-8d %-20s\n", p, serviceName(p))
	}
	fmt.Printf("\n%d open port(s) found.\n", len(openPorts))
}
