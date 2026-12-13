package config

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr    NetAddress
	BaseURL string
}

type NetAddress struct {
	Host string
	Port int
}

var (
	_ flag.Value = (*NetAddress)(nil)
	// flagLogLevel string
)

func (addr *NetAddress) String() string {
	return fmt.Sprintf("%s:%d", addr.Host, addr.Port)
}

func (addr *NetAddress) Set(flagValue string) error {
	splitted := strings.Split(flagValue, ":")
	if len(splitted) != 2 {
		return errors.New("need address in a form host:port")
	}
	addr.Host = splitted[0]
	port, err := strconv.Atoi(splitted[1])
	if err != nil {
		return err
	}
	addr.Port = port
	return nil
}

func New() *Config {
	cfg := &Config{
		Addr: NetAddress{
			Host: "localhost",
			Port: 8080,
		},
		BaseURL: "http://localhost:8080",
	}
	flag.Var(&cfg.Addr, "a", "Net address host:port")
	flag.StringVar(&cfg.BaseURL, "b", "http://localhost:8080", "Base URL of short link")
	/* flag.StringVar(&flagLogLevel, "l", "info", "log level") */
	flag.Parse()

	if addr := os.Getenv("SERVER_ADDRESS"); addr != "" {
		if err := cfg.Addr.Set(addr); err != nil {
			log.Fatalf("invalid SERVER_ADDRESS: %v", err)
		}
	}
	if base := os.Getenv("BASE_URL"); base != "" {
		cfg.BaseURL = base
	}
	/* 	if envLogLevel := os.Getenv("LOG_LEVEL"); envLogLevel != "" {
		flagLogLevel = envLogLevel
	} */

	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")

	return cfg
}
