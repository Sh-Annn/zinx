package znet

import "github.com/Sh-Annn/zinx/ziface"

// 实现时，先嵌入基类，然后根据需要对基类重写
type BaseRouter struct{}

// 方法为空是因为有的 router 可能不需要 PreHandle 和 PostHandle
func (br *BaseRouter) PreHandle(request ziface.IRequest)  {}
func (br *BaseRouter) Handle(request ziface.IRequest)     {}
func (br *BaseRouter) PostHandle(request ziface.IRequest) {}
