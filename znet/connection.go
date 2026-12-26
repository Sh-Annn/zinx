package znet

import (
	"errors"
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/Sh-Annn/zinx/utils"
	"github.com/Sh-Annn/zinx/ziface"
)

type Connection struct {
	Server ziface.IServer // 当前conn属于哪个server,在conn初始化时添加

	Conn     net.Conn // 当前连接的 socket 套接字
	ConnID   uint32   // 当前连接的 ID，也可以说是 SessionID，全局唯一
	isClosed bool     // 当前连接的 关闭状态

	// 消息管理模块，对应 msgId 和相应的处理方法
	MsgHandler ziface.IMsgHandle

	ExitBufChan chan bool // 通知当前连接 关闭/退出 的通道

	msgChan     chan []byte // 读写传递的通道
	msgBuffChan chan []byte // 用于读、写两个goroutine之间的消息通信

	property     map[string]any
	propertyLock sync.RWMutex
}

// 创建连接的方法
func NewConnection(server ziface.IServer, conn net.Conn, connID uint32, msgHandler ziface.IMsgHandle) *Connection {
	c := &Connection{
		Server:      server,
		Conn:        conn,
		ConnID:      connID,
		isClosed:    false,
		MsgHandler:  msgHandler,
		ExitBufChan: make(chan bool, 1),
		msgChan:     make(chan []byte),
		msgBuffChan: make(chan []byte, utils.GlobalObject.MaxMsgChanLen),
		property:    make(map[string]any),
	}

	c.Server.GetConnMgr().Add(c)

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
			return
		}

		// 拆包，得到 msgId 和 DataLen 存入 msg
		msg, err := dp.UnPack(headData)
		if err != nil {
			fmt.Println("unpack err:", err)
			c.ExitBufChan <- true
			return
		}

		// 根据 DataLen 将 data 存入 msg
		var data []byte
		if msg.GetDataLen() > 0 {
			data = make([]byte, msg.GetDataLen())
			_, err := io.ReadFull(c.GetConnection(), data)
			if err != nil {
				fmt.Println("read data err:", err)
				c.ExitBufChan <- true
				return
			}
		}
		msg.SetData(data)

		// 当前连接的 request 信息
		req := Request{
			conn: c,
			msg:  msg,
		}

		// 从 router 中找到注册绑定当前连接的 Handle 方法
		if utils.GlobalObject.WorkerPoolSize > 0 {
			c.MsgHandler.SendMsgToTaskQueue(&req)
		} else {
			go c.MsgHandler.DoMsgHandler(&req)
		}
	}
}

// 用来处理向客户端写回数据的 goroutine
func (c *Connection) StartWriter() {
	fmt.Println("Writer Goroutine is  running")
	defer fmt.Println(c.RemoteAddr().String(), "conn writer exit!")

	for {
		select {
		case data := <-c.msgChan:
			if _, err := c.Conn.Write(data); err != nil {
				fmt.Println("Send Data error:", err, "Conn Writer exit")
				return
			}
		case data, ok := <-c.msgBuffChan:
			if ok {
				if _, err := c.Conn.Write(data); err != nil {
					fmt.Println("Send Data error:", err, "Conn Writer exit")
					return
				}
			} else {
				fmt.Println("msgBuffChan is Closed")
				break
			}
		case <-c.ExitBufChan:
			// conn 已经关闭
			return
		}
	}
}

func (c *Connection) Start() {
	// 开启处理该连接读取到客户端数据之后的请求业务
	go c.StartReader()
	// 开启连接的写入线程
	go c.StartWriter()

	// 执行创建连接的HOOK方法
	c.Server.CallOnConnStart(c)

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
	c.Server.CallOnConnStop(c)

	c.Conn.Close()        // 关闭 socket 连接
	c.ExitBufChan <- true // 通知从缓冲队列读取数据的业务，该连接已经关闭

	c.Server.GetConnMgr().Remove(c) // 停止时在connMgr管理器中删除自身

	// 关闭全部通道
	close(c.ExitBufChan)
	close(c.msgBuffChan)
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
	c.msgChan <- msg

	return nil
}

func (c *Connection) SendBuffMsg(msgId uint32, data []byte) error {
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
	c.msgBuffChan <- msg

	return nil
}

func (c *Connection) SetProperty(key string, value any) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.property[key] = value
}

func (c *Connection) GetProperty(key string) (any, error) {
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()

	if value, ok := c.property[key]; ok {
		return value, nil
	} else {
		return nil, errors.New("no property found")
	}
}

func (c *Connection) RemoveProperty(key string) {
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	delete(c.property, key)
}
