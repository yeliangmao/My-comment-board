package model

import (
	"context"

	"github.com/hashicorp/consul/api"
	"go.uber.org/zap"
)

var Ctx = context.Background()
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
