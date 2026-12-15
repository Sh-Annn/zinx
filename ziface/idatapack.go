package ziface

// 处理 TCP 粘包问题
type IDataPack interface {
	GetHeadLen() uint32
	Pack(IMessage) ([]byte, error)   // 封包方法
	UnPack([]byte) (IMessage, error) // 解包方法
}
