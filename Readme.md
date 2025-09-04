# My-comment-board

一个基于Go构建的简单评论板演示项目，采用gRPC进行服务通信，Gin作为Web框架，支持评论管理及Excel导出功能。

## 项目介绍

My-comment-board是一个演示项目，提供基础的评论板功能，包括发布评论、获取评论以及将评论导出为Excel文件。项目采用微服务架构，使用gRPC实现服务间通信，Gin处理HTTP请求。服务发现与负载均衡通过Consul实现，数据存储使用MySQL，缓存采用Redis。

## 功能特点

- 支持带嵌套回复的评论发布（父子关系）
- 按ID获取评论
- 评论导出为XLSX格式
- 基于gRPC的服务通信
- 集成Consul的服务发现与负载均衡
- MySQL持久化数据存储
- Redis缓存（已配置，部分实现中）
- 服务健康检查机制

## 技术栈

- **后端语言**: Go 1.18+
- **Web框架**: Gin
- **RPC框架**: gRPC
- **ORM工具**: GORM
- **数据库**: MySQL
- **缓存**: Redis
- **服务发现**: Consul
- **Excel处理**: tealeg/xlsx
- **日志工具**: zap
- **服务注册**: Consul API

## 层级架构
```
├─.idea
├─comment
│  ├─comment
│  ├─commentclient
│  ├─conf
│  ├─inits
│  ├─internal
│  │  ├─logic
│  │  ├─server
│  │  └─svc
│  └─model
├─gin
│  ├─api
│  │  ├─handler
│  │  ├─middleware
│  │  └─request
│  ├─global
│  │  ├─conf
│  │  ├─model
│  │  ├─pkg
│  │  └─text
│  ├─inits
│  └─srv
│      ├─comment
│      └─verify
├─proto
└─verify
    ├─conf
    ├─inits
    ├─internal
    │  ├─logic
    │  ├─server
    │  └─svc
    ├─model
    ├─pkg
    ├─verify
    └─verifyclient
```

## 安装步骤
```bash
git clone https://github.com/yeliangmao/My-comment-board.git
cd My-comment-board
```

## 一键启动
```bash
docker-compose -f Docker_ComPose.yml up -d
```
# DemoAddr
```url
http://www.yeliangmao.cn
```