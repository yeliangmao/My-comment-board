package conf

var ConsulServerAddr string

type Conf struct {
	Mysql Mysql
	Redis Redis
}
type Mysql struct {
	Username string
	Password string
	Addr     string
	Database string
}
type Redis struct {
	Addr     string
	Password string
}

var Config Conf
