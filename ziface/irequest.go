package ziface

/*
* 把客户端请求的 连接信息 和 请求的数据 包装到 Request中
 */
type IRequest interface {
	GetConnection() IConnection // 获取请求连接信息
	GetData() []byte            // 获取请求消息的数据
	GetMsgID() uint32
}
