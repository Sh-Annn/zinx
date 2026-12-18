package znet

import (
	"fmt"
	"strconv"

	"github.com/Sh-Annn/zinx/ziface"
)

type MsgHandler struct {
	APIs map[uint32]ziface.IRouter
}

func NewMsgHandler() *MsgHandler {
	return &MsgHandler{
		APIs: make(map[uint32]ziface.IRouter),
	}
}

func (mh *MsgHandler) DoMsgHandler(request ziface.IRequest) {
	handler, ok := mh.APIs[request.GetMsgID()]
	if !ok {
		fmt.Println("api msgId=", request.GetMsgID(), "is not found!")
		return
	}

	// 执行对应方法
	handler.PreHandle(request)
	handler.Handle(request)
	handler.PostHandle(request)
}

func (mh *MsgHandler) AddRouter(msgId uint32, router ziface.IRouter) {
	// 检查是否重复
	if _, ok := mh.APIs[msgId]; ok {
		panic("repeated api, msgId=" + strconv.Itoa(int(msgId)))
	}

	// 添加 API
	mh.APIs[msgId] = router
	fmt.Println("Add api msgId=", msgId)
}
