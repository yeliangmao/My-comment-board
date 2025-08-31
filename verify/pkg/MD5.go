package pkg

import (
	"crypto/md5"
	"fmt"
)

func MD5(text string) string {
	data := []byte(text)
	has := md5.Sum(data)
	md5str1 := fmt.Sprintf("%x", has) //将[]byte转成16进制

	return md5str1
}
