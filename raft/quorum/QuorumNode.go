package quorum

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// 全局变量
var (
	// 传输用，实际没用
	EtcdAddress = "127.0.0.1"
	// 核心数值：统一维护，改这里所有引用处都生效
	EtcdListeningPortStr = "10002" // etcd 端口
	EtcdListeningPortInt = 10000
	// ID传输用，实际没用
	EtcdId = "etcd"
	// 新增：原子自增的 quorumId（必须用 uint64 类型，原子操作只支持特定类型）
	// 初始值设为 1，自增后从 1 开始计数
	quorumId uint64 = 1
	// 本地 MemberID（从 embed 包传入，避免循环导入）
	LocalMemberID uint64 = 0
	// 仲裁节点列表
	QuorumNodes []*QuorumNode
	// 全局切片锁：保护 QuorumNodes 的遍历/修改/新增
	quorumMu sync.Mutex
	// 本机回环地址 + 已知端口
	etcdEndpoints = []string{"127.0.0.1:2379"}
	// 连接超时（推荐5秒）
	etcdDialTimeout = 5 * time.Second
	// 写入超时
	etcdPutTimeout = 2 * time.Second
	// etcd 数据目录（需要根据实际情况调整）
	etcdDataDir = "../server/etcd-data-node1"
)

/* 命名：加device */
type QuorumNode struct {
	// 仲裁节点的ID
	QuorumId string
	// 仲裁节点的IP地址
	QuorumHost string
	// 仲裁节点的端口号
	QuorumPort int
	// 是否已开启循环检查
	IsChecked bool
	// 是否是主仲裁节点
	IsMainnode bool
	// 是否刚注册
	IsRegistered bool
	// 是否已连接
	IsConnected bool
	// 仲裁客户端
	Qac *QuorumAsClient
	// 仲裁服务器
	Qas *QuorumAsServer
	// 锁，并发控制
	mu sync.Mutex
}

func NewQuorumNode(quorumHost string, quorumPort int) *QuorumNode {
	quorumIdStr := GetCurrentQuorumIdStr()
	return &QuorumNode{
		// 仲裁节点的ID
		QuorumId: quorumIdStr,
		// 仲裁节点的IP地址
		QuorumHost: quorumHost,
		// 仲裁节点的端口号
		QuorumPort: quorumPort,
		// 是否是主仲裁节点
		IsMainnode: false,
		// 是否刚注册
		IsRegistered: true,
		// 是否已连接
		IsConnected: false,
		// 是否已开启循环检查
		IsChecked: false,
		// 仲裁连接，etcd监听端口固定为10000
		Qac: NewQuorumAsClient(),
		// 仲裁提供服务
		Qas: NewQuorumAsServer(quorumHost, quorumPort),
		// 锁，并发控制
		mu: sync.Mutex{},
	}
}

func (qn *QuorumNode) GetQuorumId() string {
	return qn.QuorumId
}
func (qn *QuorumNode) GetQuorumHost() string {
	return qn.QuorumHost
}
func (qn *QuorumNode) GetQuorumPort() int {
	return qn.QuorumPort
}
func (qn *QuorumNode) GetIsMainnode() bool {
	return qn.IsMainnode
}
func (qm *QuorumNode) GetIsRegistered() bool {
	return qm.IsRegistered
}
func (qm *QuorumNode) GetIsConnected() bool {
	return qm.IsConnected
}
func (qm *QuorumNode) SetQuorumId(quorumId string) {
	qm.QuorumId = quorumId
}
func (qm *QuorumNode) SetQuorumHost(quorumHost string) {
	qm.QuorumHost = quorumHost
}
func (qm *QuorumNode) SetQuorumPort(quorumPort int) {
	qm.QuorumPort = quorumPort
}
func (qm *QuorumNode) SetIsMainnode(isMainnode bool) {
	qm.IsMainnode = isMainnode
}
func (qm *QuorumNode) SetRegistered(IsRegistered bool) {
	qm.IsRegistered = IsRegistered
}
func (qm *QuorumNode) SetIsConnected(IsConnected bool) {
	qm.IsConnected = IsConnected
}

// 新增：获取当前 ID（字符串类型）
func GetCurrentQuorumIdStr() string {
	// 第一步：原子读取最新的 uint64 值（保证并发安全）
	currentId := atomic.LoadUint64(&quorumId)
	// 第二步：转换成字符串（strconv.FormatUint 专门处理无符号整数）
	return strconv.FormatUint(currentId, 10) // 10 表示十进制
}
