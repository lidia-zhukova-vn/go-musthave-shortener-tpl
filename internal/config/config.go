package config

import (
	"errors"
	"flag"
	"fmt"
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

var Cfg = &Config{
	Addr: NetAddress{
		Host: "localhost",
		Port: 8080,
	},
	BaseURL: "http://localhost:8080",
}

func (addr *NetAddress) String() string {
	return fmt.Sprintf("%s:%d", addr.Host, addr.Port)
}

func (addr *NetAddress) Set(flagValue string) error {
	splitted := strings.Split(flagValue, ":")
	if len(splitted) != 2 {
		return errors.New("Need address in a form host:port")
	}
	addr.Host = splitted[0]
	port, err := strconv.Atoi(splitted[1])
	if err != nil {
		return err
	}
	addr.Port = port
	return nil
}

// func New() *Config {
func New() {
	_ = flag.Value(&Cfg.Addr)
	// проверка реализации
	flag.Var(&Cfg.Addr, "a", "Net address host:port")
	flag.StringVar(&Cfg.BaseURL, "b", "http://localhost:8080", "Base URL of short link")
	flag.Parse()
	Cfg.BaseURL = strings.TrimRight(Cfg.BaseURL, "/")
	//fmt.Println(addr.Host)
	//fmt.Println(addr.Port)
	//return Cfg
}
