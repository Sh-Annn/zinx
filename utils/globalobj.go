package utils

import (
	"encoding/json"
	"os"

	"github.com/Sh-Annn/zinx/ziface"
)

type Globalobj struct {
	TcpServer ziface.IServer // 全局 Server 对象
	Host      string         // 当前服务器 IP
	Port      int            // 当前服务器主机监听的端口
	Name      string         // 当前服务器名称

	Version          string // 当前服务器版本
	MaxPacketSize    uint32 // 最大数据包长度
	MaxConn          int    // 当前服务器主机允许的最大连接数
	WorkerPoolSize   uint32 // Woker池的数量
	MaxWorkerTaskLen uint32 // Woker对应富足的任务队列最大任务存储数量

	MaxMsgChanLen uint32

	ConfFilePath string
}

var GlobalObject *Globalobj

// 读取用户配置文件
func (g *Globalobj) Reload() {
	data, err := os.ReadFile("conf/zinx.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(data, &GlobalObject)
	if err != nil {
		panic(err)
	}
}

// init 方法会默认加载，这会自动赋值给 GlobalObject 并调用 Reload()
func init() {
	// 初始化设置一些默认值
	GlobalObject = &Globalobj{
		Name:             "ZinxServerName",
		Version:          "V0.4",
		Host:             "0.0.0.0",
		Port:             7777,
		MaxConn:          12000,
		MaxPacketSize:    4096,
		ConfFilePath:     "conf/zinx.json",
		WorkerPoolSize:   10,
		MaxWorkerTaskLen: 1024,
	}

	// 初始化后从配置文件读取参数
	GlobalObject.Reload()
}
