package znet

import (
	"fmt"
	"strconv"

	"github.com/Sh-Annn/zinx/utils"
	"github.com/Sh-Annn/zinx/ziface"
)

type MsgHandler struct {
	APIs           map[uint32]ziface.IRouter // 存放每个MsgId对应的处理方法
	WorkerPoolSize uint32                    // Woker池的数量
	TaskQueue      []chan ziface.IRequest    // Woker负责取任务的消息队列
}

func NewMsgHandler() *MsgHandler {
	return &MsgHandler{
		APIs:           make(map[uint32]ziface.IRouter),
		WorkerPoolSize: utils.GlobalObject.WorkerPoolSize,
		// 一个worker对应一个queue
		TaskQueue: make([]chan ziface.IRequest, utils.GlobalObject.WorkerPoolSize),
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

// 启动一个Worker工作流程
func (mh *MsgHandler) StartOneWorker(workerID int, taskQueue chan ziface.IRequest) {
	fmt.Println("worker ID=", workerID, "is started.")

	for {
		select {
		// 有消息则去除队列的Request，并执行绑定的业务方法
		case request := <-taskQueue:
			mh.DoMsgHandler(request)
		}
	}
}

func (mh *MsgHandler) StartWorkerPool() {
	for i := 0; i < int(mh.WorkerPoolSize); i++ {
		mh.TaskQueue[i] = make(chan ziface.IRequest, utils.GlobalObject.MaxWorkerTaskLen)

		go mh.StartOneWorker(i, mh.TaskQueue[i])
	}
}

// 将消息交给TaskQueue,由worker进行处理
func (mh *MsgHandler) SendMsgToTaskQueue(request ziface.IRequest) {
	// 根据ConnID来分配当前的连接应该由哪个worker负责处理
	// 轮询的屏绝分配法则
	workerID := request.GetConnection().GetConnID() % mh.WorkerPoolSize
	fmt.Println("Add ConnID", request.GetConnection().GetConnID(), "request msgID=", request.GetMsgID(), "to workerID=", workerID)

	// 将请求消通过chan发送给任务队列
	mh.TaskQueue[workerID] <- request
}
