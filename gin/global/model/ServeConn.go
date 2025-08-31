package model

import (
	"Gin/srv/comment"
	"Gin/srv/verify"

	"google.golang.org/grpc"
)

type CommentClientAndConn struct {
	comment.CommentClient
	Conn *grpc.ClientConn
}
type VerifyClientAndConn struct {
	verify.VerifyClient
	Conn *grpc.ClientConn
}

var CommentCount int
var CommentIndex []string
var CommentConnMap = make(map[string]CommentClientAndConn)
var VerifyCount int
var VerifyIndex []string
var VerifyConnMap = make(map[string]VerifyClientAndConn)
