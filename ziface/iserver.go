package ziface

// 服务器接口
type IServer interface {
	Start()
	Stop()
	Serve()
	AddRouter(msgId uint32, router IRouter) // 路由功能
	GetConnMgr() IConnManager               // 得到链接管理
}
