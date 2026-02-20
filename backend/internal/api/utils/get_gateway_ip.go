package utils

import (
	"github.com/jackpal/gateway"
)

func GetGatewayIP() (string, error) {
	ip, err := gateway.DiscoverGateway()
	if err != nil {
		return "", err
	}
	return ip.String(), nil
}
