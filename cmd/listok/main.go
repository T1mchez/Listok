package main

import (
	"flag"
	"fmt"
	"listok/internal/bootstrap"

	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func main() {
	lan := flag.Bool("lan", false, "share on private network")
	test := flag.Bool("test", false, "use isolated test folder")
	flag.Parse()
	exe, e := os.Executable()
	check(e)
	dir := filepath.Join(filepath.Dir(exe), "data")
	addr := "127.0.0.1:8765"
	if *lan {
		addr = ":8765"
	}
	if *test {
		dir = filepath.Join(filepath.Dir(exe), ".build", "testdata")
		addr = "127.0.0.1:18765"
	}
	listener, e := net.Listen("tcp4", addr)
	check(e)
	handler, key, e := bootstrap.Open(dir)
	check(e)
	url := "http://" + listener.Addr().String() + "/#" + string(key)
	if *lan {
		url = "http://127.0.0.1:8765/#" + string(key)
		ips, _ := net.InterfaceAddrs()
		for _, a := range ips {
			ip, _, _ := net.ParseCIDR(a.String())
			if ip.To4() != nil && ip.IsPrivate() {
				fmt.Printf("LAN http://%s:8765/#%s\n", ip, key)
			}
		}
	}
	fmt.Println("Listok", url, "\nKeep this window open. Ctrl+C to stop.")
	if !*test {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	server := http.Server{Handler: handler, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(server.Serve(listener))
}
