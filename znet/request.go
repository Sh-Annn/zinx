package znet

import (
	"github.com/Sh-Annn/zinx/ziface"
)

type Request struct {
	conn ziface.IConnection // 已经和客户端建立的连接
	data []byte             // 客户端的请求数据
}

// 获取 请求 的连接信息
func (r *Request) GetConnection() ziface.IConnection {
	return r.conn
}

// 获取 请求消息 的数据
func (r *Request) GetData() []byte {
	return r.data
}
