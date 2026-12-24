package config

import (
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

const (
	defaultHTTPHost = "127.0.0.1"
	defaultHTTPPort = 8080
)

// LoadHTTPAddress keeps the Go API origin on loopback for the local tunnel.
func LoadHTTPAddress() (string, error) {
	return settings(nil).loadHTTPAddress()
}

func (s settings) loadHTTPAddress() (string, error) {
	host := defaultHTTPHost
	if value, ok := s.lookup("HTTP_HOST"); ok {
		address, err := netip.ParseAddr(strings.TrimSpace(value))
		if err != nil || !address.IsLoopback() || address.Zone() != "" {
			return "", errors.New("HTTP_HOST must be a loopback IP address without a zone")
		}
		host = address.String()
	}

	port := defaultHTTPPort
	if value, ok := s.lookup("HTTP_PORT"); ok {
		var err error
		port, err = strconv.Atoi(strings.TrimSpace(value))
		if err != nil || port < 1 || port > 65535 {
			return "", errors.New("HTTP_PORT must be an integer between 1 and 65535")
		}
	}

	return net.JoinHostPort(host, strconv.Itoa(port)), nil
}
