package http_server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type options struct {
	port         *int
	readTimeOut  *int
	writeTimeOut *int
	idleTimeOut  *int
}

type Option func(*options) error

func WithPort(port *int) Option {
	return func(o *options) error {
		o.port = port
		return nil
	}
}

func WithReadTimeOut(readTimeOut *int) Option {
	return func(o *options) error {
		o.readTimeOut = readTimeOut
		return nil
	}
}

func WithWriteTimeOut(writeTimeOut *int) Option {
	return func(o *options) error {
		o.writeTimeOut = writeTimeOut
		return nil
	}
}

func WithIdleTimeOut(idleTimeOut *int) Option {
	return func(o *options) error {
		o.idleTimeOut = idleTimeOut
		return nil
	}
}

func NewServer(addr string, r http.Handler, opts ...Option) (http.Server, error) {
	var cfg options

	for _, opt := range opts {
		err := opt(&cfg)
		if err != nil {
			return http.Server{}, err
		}
	}

	port := 8080
	writeTimeOut := 10
	readTimeOut := 10
	idleTimeOut := 40

	if cfg.port == nil || *cfg.port == 0 {
		cfg.port = &port
	}
	if cfg.writeTimeOut == nil || *cfg.writeTimeOut == 0 {
		cfg.writeTimeOut = &writeTimeOut
	}
	if cfg.readTimeOut == nil || *cfg.readTimeOut == 0 {
		cfg.readTimeOut = &readTimeOut
	}
	if cfg.idleTimeOut == nil || *cfg.idleTimeOut == 0 {
		cfg.idleTimeOut = &idleTimeOut
	}

	if addr == "" || addr != "localhost" {
		addr = "localhost"
	}
	addr += ":" + strconv.Itoa(*cfg.port)

	return http.Server{Addr: addr, Handler: r, ReadTimeout: time.Duration(*cfg.readTimeOut * int(time.Second)), WriteTimeout: time.Duration(*cfg.writeTimeOut * int(time.Second)), IdleTimeout: time.Duration(*cfg.idleTimeOut * int(time.Second))}, nil
}

func ShowSettingsConfig(cfg *http.Server) {
	fmt.Printf("Address: %s\nWriteTimeOut: %v\nReadTimeOut: %v\nIdleTimeOut: %v\n", cfg.Addr, cfg.WriteTimeout, cfg.ReadTimeout, cfg.IdleTimeout)
}
