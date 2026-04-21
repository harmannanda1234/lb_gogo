package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

type Server interface {
	Address() string
	IsAlive() bool
	Serve(rw http.ResponseWriter, r *http.Request)
}

type LoadBal struct {
	port    string
	RRcount int
	servers []Server
}

type simServer struct {
	address string
	proxy   *httputil.ReverseProxy
}

func newSimpleServer(address string) *simServer {
	serverUrl, err := url.Parse(address)
	handlerr(err)
	return &simServer{
		address: address,
		proxy:   httputil.NewSingleHostReverseProxy(serverUrl),
	}
}

func LoadBalancer(port string, servers []Server) *LoadBal {
	return &LoadBal{
		port:    port,
		RRcount: 0,
		servers: servers,
	}
}

func handlerr(err error) {
	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
}

func (lb *LoadBal) getNextFunc() Server {
	n := len(lb.servers)

	for i := 0; i < n; i++ {
		avserver := lb.servers[lb.RRcount%n]
		lb.RRcount++

		if avserver.IsAlive() {
			return avserver
		}
	}
	return nil // all servers down
}

func (lb *LoadBal) serveproxy(rw http.ResponseWriter, r *http.Request) {
	targetServer := lb.getNextFunc()

	if targetServer == nil {
		http.Error(rw, "No servers available", http.StatusServiceUnavailable)
		return
	}

	fmt.Println("forwarding request to :", targetServer.Address())
	targetServer.Serve(rw, r)
}

func (s *simServer) Address() string {
	return s.address
}

func (s *simServer) IsAlive() bool {
	return true
}

func (s *simServer) Serve(rw http.ResponseWriter, r *http.Request) {
	s.proxy.ServeHTTP(rw, r)
}

func main() {
	servers := []Server{
		newSimpleServer("https://google.com"),
		newSimpleServer("https://youtube.com"),
		newSimpleServer("https://example.com"),
	}

	lb := LoadBalancer("8080", servers)

	handleRedirect := func(rw http.ResponseWriter, req *http.Request) {
		lb.serveproxy(rw, req)
	}

	http.HandleFunc("/", handleRedirect)

	fmt.Println("server up and running on port", lb.port)

	err := http.ListenAndServe(":"+lb.port, nil)
	handlerr(err)
}