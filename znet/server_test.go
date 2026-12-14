package znet

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/Sh-Annn/zinx/ziface"
)

// 模拟 Client
func ClientTest(t *testing.T) {
	fmt.Println("Client Test ... Start")

	// 3 秒后发起测试，目的是等待服务端启动
	time.Sleep(3 * time.Second)

	conn, err := net.Dial("tcp", "127.0.0.1:7777")
	if err != nil {
		fmt.Println("client start err, exit!")
		return
	}

	for {
		_, err := conn.Write([]byte("Hello Zinx"))
		if err != nil {
			fmt.Println("write error err:", err)
			return
		}

		buf := make([]byte, 512)
		cnt, err := conn.Read(buf)
		if err != nil {
			fmt.Println("read error err:", err)
			return
		}

		fmt.Printf(" server call back: %s, cnt = %d\n", buf, cnt)
		time.Sleep(1 * time.Second)
	}
}

type PingRouter struct {
	BaseRouter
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
func TestServer(t *testing.T) {
	// 服务端测试
	// 1. 创建句柄
	s := NewServer("[zinx V0.3]")
	s.AddRouter(&PingRouter{})

	go ClientTest(t)

	// 2. 开启服务
	s.Serve()
}
