package znet

import (
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/Sh-Annn/zinx/ziface"
)

type Connection struct {
	Conn     net.Conn // 当前连接的 socket 套接字
	ConnID   uint32   // 当前连接的 ID，也可以说是 SessionID，全局唯一
	isClosed bool     // 当前连接的 关闭状态

	Router ziface.IRouter // 当前连接的处理方法 router

	ExitBufChan chan bool // 通知当前连接 关闭/退出 的通道
}

// 创建连接的方法
func NewConnection(conn net.Conn, connID uint32, router ziface.IRouter) *Connection {
	c := &Connection{
		Conn:        conn,
		ConnID:      connID,
		isClosed:    false,
		Router:      router,
		ExitBufChan: make(chan bool, 1),
	}
	return c
}

func (c *Connection) StartReader() {
	fmt.Println("Reader Goroutine is  running")
	defer fmt.Println(c.RemoteAddr().String(), "conn reader exit!")
	defer c.Stop()

	for {
		// 创建解包对象
		dp := NewDataPack()

		// 读取客户端 Msg Head 数据
		headData := make([]byte, dp.GetHeadLen())
		_, err := io.ReadFull(c.GetConnection(), headData)
		if err != nil {
			fmt.Println("read msg head err:", err)
			c.ExitBufChan <- true
			continue
		}

		// 拆包，得到 msgId 和 DataLen 存入 msg
		msg, err := dp.UnPack(headData)
		if err != nil {
			fmt.Println("unpack err:", err)
			c.ExitBufChan <- true
			continue
		}

		// 根据 DataLen 将 data 存入 msg
		var data []byte
		if msg.GetDataLen() > 0 {
			data = make([]byte, msg.GetDataLen())
			_, err := io.ReadFull(c.GetConnection(), data)
			if err != nil {
				fmt.Println("read data err:", err)
				c.ExitBufChan <- true
				continue
			}
		}
		msg.SetData(data)

		// 当前连接的 request 信息
		req := Request{
			conn: c,
			msg:  msg,
		}

		// 从 router 中找到注册绑定当前连接的 Handle 方法
		go func(request ziface.IRequest) {
			c.Router.PreHandle(request)
			c.Router.Handle(request)
			c.Router.PostHandle(request)
		}(&req)
	}
}

func (c *Connection) Start() {
	// 开启处理该连接读取到客户端数据之后的请求业务
	go c.StartReader()

	// 阻塞 Connection 的主线程
	for {
		select {
		case <-c.ExitBufChan: // 得到退出信号，不再阻塞
			return
		}
	}
}

func (c *Connection) Stop() {
	// 1. 如果连接在处理过程中发生错误导致信号已经是关闭状态
	if c.isClosed == true {
		return
	}

	c.isClosed = true

	// TODO Connection Stop() 如果用户注册了该链接的关闭回调业务，那么在此刻应该显示调用

	c.Conn.Close()        // 关闭 socket 连接
	c.ExitBufChan <- true // 通知从缓冲队列读取数据的业务，该连接已经关闭
	close(c.ExitBufChan)  // 关闭全部通道
}

// 从当前连接获取原始的 socket TCPConn
func (c *Connection) GetConnection() net.Conn {
	return c.Conn
}

// 获取当前连接 ID
func (c *Connection) GetConnID() uint32 {
	return c.ConnID
}

// 获取远程客户端地址信息
func (c *Connection) RemoteAddr() net.Addr {
	return c.Conn.RemoteAddr()
}

func (c *Connection) SendMsg(msgId uint32, data []byte) error {
	if c.isClosed == true {
		return errors.New("connection closed when send msg")
	}

	// 将 data 封包，并且发送
	dp := NewDataPack()
	msg, err := dp.Pack(NewMessage(msgId, data))
	if err != nil {
		fmt.Println("Pack error msg id=", msgId)
		return errors.New("pack msg error")
	}

	// 写回客户端
	if _, err := c.Conn.Write(msg); err != nil {
		fmt.Println("Write msg error id=", msgId)
		c.ExitBufChan <- true
		return errors.New("conn write error")
	}

	return nil
}
