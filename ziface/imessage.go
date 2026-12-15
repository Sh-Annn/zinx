package ziface

/*
* 将一个请求的消息封装到 Message 中，定义抽象层接口
* 包含 ID 、数据、数据长度
 */
type IMessage interface {
	// 获取相关信息
	GetMsgId() uint32
	GetData() []byte
	GetDataLen() uint32

	// 设置相关信息
	SetMsgId(uint32)
	SetData([]byte)
	SetDataLen(uint32)
}
