package ziface

import "net"

// 定义连接接口
type IConnection interface {
	Start()
	Stop()

	/*
	* 获取当前连接 ID
	* 从当前连接获取原始的 socket TCPConn GetTCPConnection() *net.TCPConn
	* 获取远程客户端地址信息 RemoteAddr() net.Addr
	 */
	GetConnID() uint32
	GetConnection() net.Conn
	SendMsg(msgId uint32, data []byte) error
	SendBuffMsg(msgId uint32, data []byte) error // 带缓冲发送消息接口

	SetProperty(key string, value any)   // 设置连接属性
	GetProperty(key string) (any, error) // 获取连接属性
	RemoveProperty(key string)           // 溢出连接属性
}

//
/*
* 统一处理链接业务的接口
* 1. socket 原生链接
* 2. 客户端请求的数据
* 3. 数据的长度
* 想要指定一个conn的处理业务，只要定义⼀个HandFunc类型的函数，然后和该链接绑定就可以了
 */
type HandleFunc func(*net.TCPConn, []byte, int) error
