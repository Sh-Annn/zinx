package main

import (
	"fmt"
	"net"
	"time"
)

// 模拟 Client
func main() {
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
