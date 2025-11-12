package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
)

const defaultPort = 7540

func getPort() int {

	if portEnv := os.Getenv("TODO_PORT"); portEnv != "" {
		port, err := strconv.Atoi(portEnv)
		if err != nil {
			return defaultPort
		}
		return port
	}
	return defaultPort
}

func Run() error {
	port := getPort()
	http.Handle("/", http.FileServer(http.Dir("web")))
	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}
