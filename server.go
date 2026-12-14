package main

import (
	"fmt"
	"github.com/Sh-Annn/zinx/ziface"
	"github.com/Sh-Annn/zinx/znet"
)

type PingRouter struct {
	znet.BaseRouter
}

func (this *PingRouter) PreHandle(request ziface.IRequest) {
	fmt.Println("Call Router PreHandle")
	_, err := request.GetConnection().GetConnection().Write([]byte("before ping ...\n"))
	if err != nil {
		fmt.Println("call back ping ping ping error")
	}
}

func (this *PingRouter) Handle(request ziface.IRequest) {
	fmt.Println("Call Router Handle")
	_, err := request.GetConnection().GetConnection().Write([]byte("ping ...\n"))
	if err != nil {
		fmt.Println("call back ping ping ping error")
	}
}

func (this *PingRouter) PostHandle(request ziface.IRequest) {
	fmt.Println("Call Router PostHandle")
	_, err := request.GetConnection().GetConnection().Write([]byte("after ping ...\n"))
	if err != nil {
		fmt.Println("call back ping ping ping error")
	}
}

// 模拟 Server
func main() {
	// 服务端测试
	// 1. 创建句柄
	s := znet.NewServer("[zinx V0.3]")
	s.AddRouter(&PingRouter{})

	// 2. 开启服务
	s.Serve()
}
