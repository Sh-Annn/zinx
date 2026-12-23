package ziface

// 服务器接口
type IServer interface {
	Start()
	Stop()
	Serve()
	AddRouter(msgId uint32, router IRouter) // 路由功能
	GetConnMgr() IConnManager               // 得到链接管理

	SetOnConnStart(func(IConnection)) // Server 的连接创建时的HOOK函数
	SetOnConnStop(func(IConnection))  // Server 的连接断开时的HOOK函数
	CallOnConnStart(conn IConnection) // 调用连接onConnStart时的HOOK函数
	CallOnConnStop(conn IConnection)  // 调用连接onConnStop时的HOOK函数
}
