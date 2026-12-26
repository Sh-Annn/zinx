package main

import (
	"fmt"

	"github.com/Sh-Annn/zinx/ziface"
	"github.com/Sh-Annn/zinx/znet"
)

type PingRouter struct {
	znet.BaseRouter
}

func (this *PingRouter) Handle(request ziface.IRequest) {
	fmt.Println("Call Router Handle")
	fmt.Println("Received from msgId=", request.GetMsgID(), "data=", string(request.GetData()))

	// 回写数据
	if err := request.GetConnection().SendMsg(0, []byte("ping...ping...ping")); err != nil {
		fmt.Println(err)
	}
}

type HelloZinxRouter struct {
	znet.BaseRouter
}

func (this *HelloZinxRouter) Handle(request ziface.IRequest) {
	fmt.Println("Call HelloZinx Handle")
	fmt.Println("Received from msgId=", request.GetMsgID(), "data=", string(request.GetData()))

	// 回写数据
	if err := request.GetConnection().SendMsg(1, []byte("Hello zinx v0.6")); err != nil {
		fmt.Println(err)
	}
}

// 创建连接时执行
func DoConnectionBegin(conn ziface.IConnection) {
	fmt.Println("DoConnectionBegin is Called ...")

	fmt.Println("Set conn Name, Home done!")
	conn.SetProperty("Name", "django")
	conn.SetProperty("Home", "https://example.com")

	err := conn.SendMsg(2, []byte("DoConnection BEGIN..."))
	if err != nil {
		fmt.Println(err)
	}
}

// 连接断开时执行
func DoConnectionLost(conn ziface.IConnection) {
	if name, err := conn.GetProperty("Name"); err == nil {
		fmt.Println("Conn Property Name=", name)
	}
	if home, err := conn.GetProperty("Home"); err == nil {
		fmt.Println("Conn Property Name=", home)
	}

	fmt.Println("DoConnectionLost is Called ...")
}

// 模拟 Server
func main() {
	// 服务端测试
	// 1. 创建句柄
	s := znet.NewServer("[zinx V0.5]")

	s.SetOnConnStart(DoConnectionBegin)
	s.SetOnConnStop(DoConnectionLost)

	s.AddRouter(0, &PingRouter{})
	s.AddRouter(1, &HelloZinxRouter{})

	// 2. 开启服务
	s.Serve()
}

// ====================== V0.5 ======================
// func main() {
// 	listener, err := net.Listen("tcp", "127.0.0.1:7777")
// 	if err != nil {
// 		fmt.Println("server listen err:", err)
// 		return
// 	}

// 	for {
// 		conn, err := listener.Accept()
// 		if err != nil {
// 			fmt.Println("server accept err:", err)
// 		}

// 		// 创建服务器 goroutine ，负责从客户端 goroutine 读取粘包的数据，然后进行解析
// 		go func(conn net.Conn) {
// 			dp := znet.NewDataPack()
// 			for {
// 				// 1. 先读出数据流中的 head 数据
// 				headData := make([]byte, dp.GetHeadLen())
// 				_, err := io.ReadFull(conn, headData)
// 				if err != nil {
// 					fmt.Println("read head err")
// 					break
// 				}

// 				// 将 headData 字节流，拆包到 msg 中
// 				msgHead, err := dp.UnPack(headData)
// 				if err != nil {
// 					fmt.Println("server unpack err:", err)
// 					return
// 				}

// 				if msgHead.GetDataLen() > 0 {
// 					// msg 有数据，需要再次读取 data 数据
// 					msg := msgHead.(*znet.Message)
// 					msg.Data = make([]byte, msg.GetDataLen())

// 					// 根据 DataLen 从 io 中读取字节
// 					_, err := io.ReadFull(conn, msg.Data)
// 					if err != nil {
// 						fmt.Println("server unpack data err:", err)
// 						return
// 					}

// 					fmt.Println("===> Recv Msg: ID=", msg.Id, ", len=", msg.DataLen, "data=", string(msg.Data))
// 				}
// 			}
// 		}(conn)
// 	}
// }
