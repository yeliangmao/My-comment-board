package inits

import (
	"Gin/global/conf"
	"Gin/global/model"
	"Gin/srv/comment"
	"Gin/srv/verify"
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/hashicorp/consul/api"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func Init() {
	var err error
	NewLogger()
	GetAllKey()
	model.ConsulConn, err = NewConsulDiscovery(conf.ConsulServerAddr)
	if err != nil {
		model.Logger.Fatal("NewConsulDiscovery", zap.Error(err))
	}
	ConsulFindAndConnComment()
	ConsulFindAndConnVerify()
	consul_ticker := time.Ticker{C: time.Tick(time.Second * 10)}
	go TickerGerServes(consul_ticker)

}

func TickerGerServes(ticker time.Ticker) {
	for _ = range ticker.C {
		ConsulFindAndConnComment()
		ConsulFindAndConnVerify()
	}
}
func ConsulFindAndConnVerify() {
	VerifyServes, err := DiscoverServices(model.ConsulConn, "verify")
	if err != nil {
		model.Logger.Error("DiscoverServices", zap.Error(err))
	}
	var VerifyIds = make(map[string]bool)
	VerifyMutex := sync.Mutex{}
	VerifyMutex.Lock()
	var NewVerifyIds []string
	defer VerifyMutex.Unlock()
	for _, service := range VerifyServes {
		NewVerifyIds = append(NewVerifyIds, service.Id)
		if _, ok := model.VerifyConnMap[service.Id]; !ok {
			client, conn, err := VerifyConn(service.Addr)
			if err != nil {
				continue
			}
			var VerifyCC = model.VerifyClientAndConn{
				VerifyClient: client,
				Conn:         conn,
			}
			model.VerifyConnMap[service.Id] = VerifyCC
		}
		VerifyIds[service.Id] = true
	}
	model.VerifyIndex = NewVerifyIds
	for s, _ := range model.VerifyConnMap {
		if _, ok := VerifyIds[s]; !ok {
			model.VerifyConnMap[s].Conn.Close()
			delete(model.VerifyConnMap, s)
		}
	}
	model.VerifyCount = 0
}
func ConsulFindAndConnComment() {
	CommentServes, err := DiscoverServices(model.ConsulConn, "comment")
	if err != nil {
		model.Logger.Error("DiscoverServices", zap.Error(err))
	}
	var CommentIds = make(map[string]bool)
	CommentMutex := sync.Mutex{}
	CommentMutex.Lock()
	defer CommentMutex.Unlock()
	var NewCommentIds []string
	for _, service := range CommentServes {
		NewCommentIds = append(NewCommentIds, service.Id)
		if _, ok := model.CommentConnMap[service.Id]; !ok {
			client, conn, err := CommentConn(service.Addr)
			if err != nil {
				continue
			}
			var CommentCC = model.CommentClientAndConn{
				CommentClient: client,
				Conn:          conn,
			}
			model.CommentConnMap[service.Id] = CommentCC
		}
		CommentIds[service.Id] = true
	}
	model.CommentIndex = NewCommentIds
	for s, _ := range model.CommentConnMap {
		if _, ok := CommentIds[s]; !ok {
			model.CommentConnMap[s].Conn.Close()
			delete(model.CommentConnMap, s)
		}
	}
	model.CommentCount = 0
}

func NewLogger() {
	var err error
	model.Logger, err = zap.NewProduction()
	if err != nil {
		fmt.Println("logger init fail")
		os.Exit(1)
	}
	model.Logger.Info("logger init success")
}

func NewConsulDiscovery(consulAddr string) (*model.ConsulDiscovery, error) {
	config := api.DefaultConfig()
	config.Address = consulAddr
	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("创建Consul客户端失败: %v", err)
	}
	model.Logger.Info("consul discovery init success")
	return &model.ConsulDiscovery{
		Client: client,
	}, nil
}

func GetAllKey() {
	GetAppKey()
	GetConsulAddr()
}

func GetConsulAddr() {
	conf.ConsulServerAddr = os.Getenv("CONSUL_SERVER_ADDR")
	if conf.ConsulServerAddr == "" {
		model.Logger.Fatal("CONSUL_SERVER_ADDR is empty")
	}
	model.Logger.Info("AppKey is read successfully")
}

func GetAppKey() {
	conf.AppKey = []byte("045FA3D012AA87C5937E1BCA4ED5FEAC")
	app_key := []byte(os.Getenv("APP_KEY"))
	if len(app_key) == 0 {
		model.Logger.Warn("App key is empty,The default configuration is already used")
		return
	}
	conf.AppKey = app_key
	model.Logger.Info("AppKey is read successfully")
}

func DiscoverServices(cd *model.ConsulDiscovery, serviceTag string) ([]*model.ConnConfig, error) {
	// 获取Consul健康检查客户端，用于查询健康的服务实例
	healthClient := cd.Client.Health()

	// 查询所有带有指定标记的健康服务实例
	// 参数说明:
	//   第一个参数: 服务名称，空字符串表示不按名称过滤
	//   第二个参数: 服务标记，按指定标记过滤服务
	//   第三个参数: 是否只返回健康的服务实例
	//   第四个参数: 查询选项，nil表示使用默认配置
	serviceEntries, _, err := healthClient.Service(serviceTag, serviceTag, true, nil)
	if err != nil {
		return nil, fmt.Errorf("查询服务失败: %v", err)
	}

	// 存储服务节点连接信息的切片
	var connConfigs []*model.ConnConfig

	// 遍历所有查询到的服务实例，提取所需信息
	for _, entry := range serviceEntries {
		// 从服务元数据中获取UUID，这里假设服务注册时将UUID存储在"uuid"元数据字段中
		uuid, exists := entry.Service.Meta["uuid"]
		if !exists {
			// 如果元数据中没有UUID，可根据实际情况处理，这里选择跳过该服务实例
			continue
		}

		// 构建服务节点的连接地址，格式为"IP:端口"
		// 如果服务注册时未指定地址，使用Consul代理节点的地址
		address := entry.Service.Address
		if address == "" {
			address = entry.Node.Address
		}
		addr := fmt.Sprintf("%s:%d", address, entry.Service.Port)

		// 将服务节点信息添加到切片中
		connConfigs = append(connConfigs, &model.ConnConfig{
			Id:   uuid,
			Addr: addr,
		})
	}
	return connConfigs, nil
}

func CommentConn(ConnAddr string) (comment.CommentClient, *grpc.ClientConn, error) {
	flag.Parse()
	// Set up a connection to the server.
	conn, err := grpc.NewClient(ConnAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		model.Logger.Error(fmt.Sprintf("did not connect: %v", err))
		return nil, nil, err
	}
	Client := comment.NewCommentClient(conn)
	model.Logger.Info("comment client connected")
	return Client, conn, nil
}
func VerifyConn(ConnAddr string) (verify.VerifyClient, *grpc.ClientConn, error) {
	flag.Parse()
	// Set up a connection to the server.
	conn, err := grpc.NewClient(ConnAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		model.Logger.Error(fmt.Sprintf("did not connect: %v", err))
		return nil, nil, err
	}
	Client := verify.NewVerifyClient(conn)
	model.Logger.Info("verify client connected")
	return Client, conn, nil
}
