package ziface

type IRouter interface {
	PreHandle(request IRequest)  // 处理 conn 前的钩子方法
	Handle(request IRequest)     // 处理 conn 的业务方法
	PostHandle(request IRequest) // 处理 conn 后的钩子方法
}
