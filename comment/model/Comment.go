package model

import "gorm.io/gorm"

type Comment struct {
	gorm.Model
	Data   string
	Pid    int64
	UserId int64
}
