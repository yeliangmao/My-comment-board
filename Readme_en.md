# My-comment-board

A simple comment board demonstration project built with Go, featuring gRPC for service communication, Gin for web framework, and support for comment management with Excel export functionality.

## Project Introduction

My-comment-board is a demo project that provides basic comment board functionality, including posting comments, retrieving comments, and exporting comments to Excel files. It adopts a microservice architecture with gRPC for inter-service communication and Gin for handling HTTP requests. Service discovery and load balancing are managed via Consul, with MySQL for data storage and Redis for caching.

## Features

- Post comments with nested reply support (parent-child relationship)
- Retrieve comments by ID
- Export comments to XLSX format
- gRPC-based service communication
- Consul-integrated service discovery and load balancing
- MySQL for persistent data storage
- Redis for caching (configured, partial implementation)
- Health check mechanism for service availability

## Tech Stack

- **Backend**: Go 1.18+
- **Web Framework**: Gin
- **RPC Framework**: gRPC
- **ORM**: GORM
- **Database**: MySQL
- **Caching**: Redis
- **Service Discovery**: Consul
- **Excel Handling**: tealeg/xlsx
- **Logging**: zap
- **Service Registration**: Consul API

## Architecture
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

## Installation Steps
```bash
git clone https://github.com/yeliangmao/My-comment-board.git
cd My-comment-board
```

##  One-button start
```bash
docker-compose -f Docker_ComPose.yml up -d
```

# DemoAddr
```url
http://www.yeliangmao.cn
```