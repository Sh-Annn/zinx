package znet

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/Sh-Annn/zinx/utils"
	"github.com/Sh-Annn/zinx/ziface"
)

type Server struct {
	Name       string // 服务器名称
	IPVersion  string // tcp 或者 其他
	IP         string
	Port       int
	msgHandler ziface.IMsgHandle   // 用来绑定 MsgId 和对应的处理方法
	ConnMgr    ziface.IConnManager // 当前Server的链接管理器

	OnConnStart func(conn ziface.IConnection) // Server 连接创建时的HOOK函数
	OnConnStop  func(conn ziface.IConnection) // Server 连接断开时的HOOK函数
}

func NewServer(name string) ziface.IServer {
	utils.GlobalObject.Reload()

	return &Server{
		Name:       utils.GlobalObject.Name,
		IPVersion:  "tcp4",
		IP:         utils.GlobalObject.Host,
		Port:       utils.GlobalObject.Port,
		msgHandler: NewMsgHandler(),
		ConnMgr:    NewConnManager(),
	}
}

// ==================== 定义当前客户端连接的 handle api ====================
func CallBackToClient(conn *net.TCPConn, data []byte, cnt int) error {
	// 回显业务
	fmt.Println("[Conn Handle] CallBackToClient ...")
	if _, err := conn.Write(data[:cnt]); err != nil {
		fmt.Println("write back buf err:", err)
		return errors.New("CallBackToClient error")
	}
	return nil
}

// ==================== 实现 ziface.iServer 里的全部接口方法  ====================
// 实现 zifaces/iserver
func (s *Server) Start() {
	fmt.Printf("[START] Server name %s ,Server listenner at IP: %s, Port %d, is starting\n", s.Name, s.IP, s.Port)
	fmt.Printf("[ZINX] Version: %s, MaxConn: %d, MaxPacketSize: %d\n",
		utils.GlobalObject.Version,
		utils.GlobalObject.MaxConn,
		utils.GlobalObject.MaxPacketSize,
	)

	// 开启一个协程做服务端业务
	go func() {
		s.msgHandler.StartWorkerPool()

		// 1. 获取 IP 地址
		addr, err := net.ResolveTCPAddr(s.IPVersion, fmt.Sprintf("%s:%d", s.IP, s.Port))
		if err != nil {
			fmt.Println("resolve tcp addr err:", err)
			return
		}

		// 2. 监听地址
		listenner, err := net.ListenTCP(s.IPVersion, addr)
		if err != nil {
			fmt.Println("listen", s.IPVersion, "err:", err)
			return
		}

		// TODO 应该有一个自动生成 ID 的方法
		var cid uint32
		cid = 0

		// 3. 启动serve网络连接服务
		for {
			// 3.1 阻塞等待客户端连接
			conn, err := listenner.AcceptTCP()
			if err != nil {
				fmt.Println("Accept err:", err)
				continue
			}

			// 3.2 TODO Server.Start() 设置服务器最大连接数量
			if s.ConnMgr.Len() >= utils.GlobalObject.MaxConn {
				conn.Close()
				continue
			}

			// 3.3 TODO Server.Start() 处理新连接请求的“业务”方法，需有 handler 和 conn 绑定
			dealConn := NewConnection(s, conn, cid, s.msgHandler)
			cid++

			go dealConn.Start()
		}
	}()
}

func (s *Server) Stop() {
	fmt.Println("[STOP] Zinx server, Name:", s.Name)

	// TODO Server.Stop() 清理相关连接信息
	s.ConnMgr.ClearConn()

}

func (s *Server) Serve() {
	s.Start()

	// TODO Server.Serve() 如果需要在启动服务时处理其他事情，在此添加

	// 阻塞，否则主go退出，listenner 也会退出
	for {
		time.Sleep(10 * time.Second)
	}
}

func (s *Server) AddRouter(msgId uint32, router ziface.IRouter) {
	s.msgHandler.AddRouter(msgId, router)
	fmt.Println("Add Router succ!")
}

func (s *Server) GetConnMgr() ziface.IConnManager {
	return s.ConnMgr
}

// 设置该Server的连接创建时HOOK函数
func (s *Server) SetOnConnStart(hookFunc func(ziface.IConnection)) {
	s.OnConnStart = hookFunc
}

// 设置该Server的连接断开时HOOK函数
func (s *Server) SetOnConnStop(hookFunc func(ziface.IConnection)) {
	s.OnConnStop = hookFunc
}

// 调用连接OnConnStart HOOK函数
func (s *Server) CallOnConnStart(conn ziface.IConnection) {
	if s.OnConnStart != nil {
		fmt.Println("---> CallOnConnStart....")
		s.OnConnStart(conn)
	}
}

// 调用连接OnConnStop HOOK函数
func (s *Server) CallOnConnStop(conn ziface.IConnection) {
	if s.OnConnStop != nil {
		fmt.Println("---> CallOnConnStop....")
		s.OnConnStop(conn)
	}
}
