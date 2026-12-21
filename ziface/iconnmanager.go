package ziface

type IConnManager interface {
	Add(conn IConnection)                   // 添加链接
	Remove(conn IConnection)                // 删除链接
	Get(connID uint32) (IConnection, error) // 使用ConnID获取链接
	Len() int                               // 获取链接数量
	ClearConn()                             // 删除并停止所有连接
}
