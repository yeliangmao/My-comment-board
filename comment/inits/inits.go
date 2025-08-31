package inits

import (
	"comment/conf"
	"comment/model"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/consul/api"
	"go.uber.org/zap"
)

const serviceTag = "comment"

func Init() {
	var err error
	NewLogger()
	GetConsulAddr()
	model.ConsulConn, err = NewConsulDiscovery(conf.ConsulServerAddr)
	if err != nil {
		model.Logger.Fatal("NewConsulDiscovery", zap.Error(err))
	}
	err = RegisterService(8080)
	if err != nil {
		model.Logger.Fatal("RegisterService", zap.Error(err))
		return
	}
	go StartHealthCheck()
	GetAllKey()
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
func GetConsulAddr() {
	conf.ConsulServerAddr = os.Getenv("CONSUL_SERVER_ADDR")
	if conf.ConsulServerAddr == "" {
		model.Logger.Fatal("CONSUL_SERVER_ADDR is empty")
	}
	model.Logger.Info("AppKey is read successfully")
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

// RegisterService 注册服务到Consul
func RegisterService(servicePort int) error {
	// 生成唯一UUID并保存到model.OnlyMark
	uuidNS, err := uuid.NewRandom()
	if err != nil {
		return fmt.Errorf("生成UUID失败: %v", err)
	}
	model.OnlyMark = uuidNS.String()
	model.Logger.Info("生成唯一服务索引", zap.String("uuid", model.OnlyMark))

	// 获取容器内地址
	containerAddr, err := getContainerIP()
	if err != nil {
		return fmt.Errorf("获取容器地址失败: %v", err)
	}
	model.Logger.Info("获取容器地址", zap.String("address", containerAddr))

	// 构建服务注册信息
	registration := &api.AgentServiceRegistration{
		ID:      model.OnlyMark, // 使用UUID作为服务ID
		Name:    serviceTag,
		Address: containerAddr,
		Port:    servicePort,
		Tags:    []string{serviceTag},
		Meta: map[string]string{
			"uuid": model.OnlyMark, // 元数据中包含uuid
		},
		Check: &api.AgentServiceCheck{
			// 这里使用TTL检查，服务需要定期发送心跳
			TTL: "10s",
			// 服务注销后，检查结果保留时间
			DeregisterCriticalServiceAfter: "30s",
		},
	}

	// 注册服务
	if err := model.ConsulConn.Client.Agent().ServiceRegister(registration); err != nil {
		return fmt.Errorf("服务注册失败: %v", err)
	}

	model.Logger.Info("服务注册成功",
		zap.String("address", containerAddr),
		zap.Int("port", servicePort),
		zap.String("uuid", model.OnlyMark))

	return nil
}

// StartHealthCheck 启动健康检查，定期向Consul发送心跳
func StartHealthCheck() {
	// 每5秒发送一次心跳，小于TTL时间（10s）
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 发送健康检查心跳
			err := model.ConsulConn.Client.Agent().UpdateTTL(
				fmt.Sprintf("service:%s", model.OnlyMark),
				"",
				api.HealthPassing,
			)
			if err != nil {
				model.Logger.Error("健康检查心跳发送失败", zap.Error(err))
			} else {
				model.Logger.Debug("健康检查心跳发送成功", zap.String("uuid", model.OnlyMark))
			}
		}
	}
}

// getContainerIP 获取容器内的IP地址
func getContainerIP() (string, error) {
	// 获取所有网络接口
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	// 遍历网络接口查找非回环地址的IPv4地址
	for _, iface := range interfaces {
		// 跳过_down状态的接口和回环接口
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			// 检查是否是IPv4地址且不是回环地址
			if ok && !ipNet.IP.IsLoopback() && ipNet.IP.To4() != nil {
				return ipNet.IP.String(), nil
			}
		}
	}

	return "", fmt.Errorf("未找到有效的容器IP地址")
}
func GetAllKey() {
	conf.Config.Mysql.Username = os.Getenv("MYSQL_USERNAME")
	conf.Config.Mysql.Password = os.Getenv("MYSQL_PASSWORD")
	conf.Config.Mysql.Addr = os.Getenv("MYSQL_ADDR")
	conf.Config.Mysql.Database = os.Getenv("MYSQL_DATABASE")
	conf.Config.Redis.Addr = os.Getenv("REDIS_ADDR")
	conf.Config.Redis.Password = os.Getenv("REDIS_PASSWORD")
}
