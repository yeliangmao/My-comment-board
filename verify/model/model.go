package model

import (
	"github.com/hashicorp/consul/api"
	"go.uber.org/zap"
)

var Logger *zap.Logger

type ConnConfig struct {
	Id   string
	Addr string
}
type ConsulDiscovery struct {
	Client *api.Client
}

var ConsulConn *ConsulDiscovery

var OnlyMark string
