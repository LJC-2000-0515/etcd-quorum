package quorum

import (
	"log"
	"strconv"
	"sync/atomic"

	pb "go.etcd.io/etcd/api/v3/quorumpb"
)

type QuorumProvider interface {
	Reserve() (*pb.LockResponse, error)
	Release() (*pb.LockResponse, error)
	IsReserved() bool
}

// 不可用的Provider，用来占位
type BiasedQuorumProvider struct {
	Status   string
	reserved bool
}

// 正式可用的Provider
type EtcdQuorumProvider struct {
	// 锁的ID(0代表假锁，1代表真锁)
	Status string
	// 是否被连接
	connected bool
	// 是否被占用
	reserved bool
	// 锁的名称
	lockResource string
	// 自身身份标识
	etcdHolder string
	// 主仲裁节点
	MainQuorumNode *QuorumNode
	// 仲裁节点客户端
	// Qc *GquorumClient
}

var QuorumProviderInstance QuorumProvider

func getLocalIP() string {
	/* TODO：获取etcd本地IP */
	return "localhost"
}

func IsQuorumDeviceReserved() bool {
	// 添加 nil 检查
	if QuorumProviderInstance == nil {
		// 可以选择返回默认值或记录警告
		log.Fatal("QuorumProviderInstance is nil, returning default value")
		return false // 或 true，取决于业务逻辑
	}
	return QuorumProviderInstance.IsReserved()
}

func NewBiasedQuorumProvider(status string) QuorumProvider {
	QuorumProviderInstance = &BiasedQuorumProvider{
		Status:   status,
		reserved: false,
	}
	return QuorumProviderInstance
}
func NewEtcdQuorumProvider(address string, portStr string, holder string) QuorumProvider {
	if address == "" {
		log.Printf("Waiting for quorum server address...")
		// 返回空真锁
		return &EtcdQuorumProvider{
			Status:         "Inactive",
			reserved:       false,
			connected:      false,
			lockResource:   "quorum_test",
			etcdHolder:     holder,
			MainQuorumNode: nil,
		}
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Printf("端口转换失败：%v,错误:%v", port, err)
	}
	QuorumProviderInstance = &EtcdQuorumProvider{
		Status:         "Active",
		reserved:       false,
		connected:      false,
		lockResource:   "quorum_test",
		etcdHolder:     holder,
		MainQuorumNode: NewQuorumNode(address, port),
	}
	//初始为主仲裁
	QuorumProviderInstance.(*EtcdQuorumProvider).MainQuorumNode.IsMainnode = true
	//暂时无用
	localIP := getLocalIP()
	localIP = "localhost"

	loginresponse, err := QuorumProviderInstance.(*EtcdQuorumProvider).MainQuorumNode.Qas.Login(localIP, EtcdListeningPortStr, holder)
	if err != nil {
		log.Fatalf("failed to login: %v", err)
	}
	if loginresponse.GetSuccess() {
		QuorumProviderInstance.(*EtcdQuorumProvider).MainQuorumNode.IsConnected = true
	}
	return QuorumProviderInstance
}

func (n *BiasedQuorumProvider) Reserve() (*pb.LockResponse, error) {
	n.reserved = true
	return &pb.LockResponse{Success: true}, nil
}

func (n *BiasedQuorumProvider) Release() (*pb.LockResponse, error) {
	n.reserved = false
	return &pb.LockResponse{Success: true}, nil
}

func (n *BiasedQuorumProvider) IsReserved() bool {
	return n.reserved
}

func (ep *EtcdQuorumProvider) Reserve() (*pb.LockResponse, error) {
	if ep.MainQuorumNode == nil {
		log.Printf("Login waiting for quorum server ...")
		return &pb.LockResponse{Success: false, Message: "Quorum server is empty"}, nil
	}
	response, err := ep.MainQuorumNode.Qas.AcquireLock(ep.lockResource, ep.etcdHolder)
	if err != nil {
		return response, nil
	}
	ep.reserved = true
	return response, nil
}

func (ep *EtcdQuorumProvider) Release() (*pb.LockResponse, error) {
	if ep.MainQuorumNode == nil {
		log.Printf("Login waiting for quorum server address...")
		return &pb.LockResponse{Success: false, Message: "Quorum server address is empty"}, nil
	}
	response, err := ep.MainQuorumNode.Qas.ReleaseLock(ep.lockResource, ep.etcdHolder)
	if err != nil {
		return response, nil
	}
	ep.reserved = false
	return response, nil
}
func (ep *EtcdQuorumProvider) IsReserved() bool {
	if ep.MainQuorumNode == nil {
		log.Printf("Login waiting for quorum server address...")
		return false
	}
	return ep.reserved
}

// ReplaceableQuorumProvider 可并发安全替换的QuorumProvider
type ReplaceableQuorumProvider struct {
	provider atomic.Value
}

// 原子读取内部Provider，调用其方法
func (r *ReplaceableQuorumProvider) Reserve() (*pb.LockResponse, error) {
	p := r.provider.Load()
	if p == nil {
		// 兜底：返回和BiasedQuorumProvider一致的默认值
		return &pb.LockResponse{Success: true}, nil
	}
	return p.(QuorumProvider).Reserve()
}

func (r *ReplaceableQuorumProvider) Release() (*pb.LockResponse, error) {
	p := r.provider.Load()
	if p == nil {
		// 兜底：返回和BiasedQuorumProvider一致的默认值
		return &pb.LockResponse{Success: true}, nil
	}
	return p.(QuorumProvider).Release()
}

func (r *ReplaceableQuorumProvider) IsReserved() bool {
	p := r.provider.Load()
	if p == nil {
		// 兜底：默认返回false（未保留）
		return false
	}
	return p.(QuorumProvider).IsReserved()
}

// Replace 原子替换内部的QuorumProvider实例
func NewReplaceableQuorumProvider() *ReplaceableQuorumProvider {
	rp := &ReplaceableQuorumProvider{}
	defaultProvider := NewEtcdQuorumProvider("", "", "blind")
	rp.provider.Store(defaultProvider)
	return rp
}

// 修正Replace方法：参数必须是接口类型，且打印日志
func (r *ReplaceableQuorumProvider) Replace(newQP QuorumProvider) {
	// 执行Store
	r.provider.Store(newQP)
	log.Printf("[Replace] Store成功,类型匹配")
}
