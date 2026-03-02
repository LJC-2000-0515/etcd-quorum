package quorum

import (
	"context"
	"fmt"
	"log"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	pb "go.etcd.io/etcd/api/v3/quorumpb"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/api/v3/etcdserverpb"
	"go.etcd.io/etcd/api/v3/mvccpb"
	"google.golang.org/grpc"
)

type discoveryServer struct {
	pb.UnimplementedQuorumServiceServer                 // 兼容未实现的方法（必填）
	ql                                  *QuorumListener // 指向GquorumClient实例
}

type QuorumAsClient struct {
	heartbeatCount    int          // 心跳计数
	isHeartbeat       bool         // 是否已启动心跳检查
	heartbeatLasttime time.Time    // 最后心跳时间
	ticker            *time.Ticker // 保存定时器引用
}

type QuorumListener struct {
	//监听端口
	discoveryListener net.Listener
	//grpc服务端
	grpcServer *grpc.Server
}

func NewQuorumAsClient() *QuorumAsClient {
	qac := &QuorumAsClient{
		isHeartbeat:    false,
		heartbeatCount: 0,
	}

	return qac
}

func StartListener() error {
	ql := &QuorumListener{}
	addr := ":" + EtcdListeningPortStr
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("无法开启监听端口")
		return err
	}
	ql.discoveryListener = listener
	log.Printf("正在监听服务器发现端口: %s\n", addr)
	// 创建gRPC服务器实例
	ql.grpcServer = grpc.NewServer()
	// 注册DiscoveryService实现
	discoverySrv := &discoveryServer{
		pb.UnimplementedQuorumServiceServer{},
		ql,
	}
	pb.RegisterQuorumServiceServer(ql.grpcServer, discoverySrv)

	// 在goroutine中启动gRPC服务器（避免阻塞当前方法）
	go func() {
		if err := ql.grpcServer.Serve(ql.discoveryListener); err != nil {
			fmt.Printf("gRPC服务器启动失败: %v\n", err)
		}
	}()

	return nil

}

func (s *discoveryServer) Register(
	ctx context.Context,
	req *pb.RegisterRequest, // gRPC 自动解析后的请求对象
) (*pb.RegisterResponse, error) {
	// ========== 解析 RegisterRequest 的所有参数（核心） ==========
	// proto 中的 service_name → Go 中自动转为驼峰命名 ServiceName
	id := req.ServerQuorumId
	// proto 中的 host → Go 中 Host
	host := req.ServerQuorumHost
	// proto 中的 port → Go 中 Port（int32 类型）
	port := req.ServerQuorumPort

	// 打印参数（验证解析结果）
	log.Println("=== 解析到 RegisterRequest 参数 ===")
	log.Printf("quorum_id: %s\n", id)
	log.Printf("quorum_host: %s\n", host)
	log.Printf("quorum_port: %d\n", port)

	// ========== 业务逻辑（示例：简单校验 + 返回响应） ==========
	var success bool
	var message string
	if id == "" || host == "" || port <= 0 || port > 65535 {
		success = false
		message = "参数无效:service_name/host 不能为空,port 需在 1-65535 之间"
	} else {
		success = true
		message = "服务注册成功"
	}

	// 构建完整地址
	serverAddressandPort := fmt.Sprintf("%s:%d", host, port)
	log.Printf("成功注册: %s\n", serverAddressandPort)

	// ========== 并发安全操作 QuorumNodes ==========
	quorumMu.Lock() // 加全局锁：保护切片的遍历/修改/新增
	defer quorumMu.Unlock()

	//存储quorum节点信息
	Newnode := true

	/* 我想在这里加入逻辑：检查QuorumNodes中是否已经存在相同host的QuorumNode，如果没有，则新建一个加入进去*/
	for _, quorumnode := range QuorumNodes {
		if quorumnode.QuorumHost == host {
			quorumnode.IsRegistered = true
			Newnode = false
			break
		}
	}

	// 如果是新的仲裁节点
	if Newnode {
		// 1. 先创建新的QuorumNode实例（用当前host，而非循环变量）
		newQuorumNode := NewQuorumNode(host, int(port))
		// 2. 正确使用append：切片在前，新元素在后
		QuorumNodes = append(QuorumNodes, newQuorumNode)
		log.Printf("新增仲裁节点：%s", host)
		// 3. 直接登录
		response, err := newQuorumNode.Qas.Login(EtcdAddress, EtcdListeningPortStr, EtcdId)
		if err != nil {
			log.Printf("节点%v登录失败,错误信息为%v", newQuorumNode.GetQuorumHost(), err)
		}
		if response.GetSuccess() {
			newQuorumNode.SetIsConnected(true)
			etcdClient, err := clientv3.New(clientv3.Config{
				Endpoints:   etcdEndpoints,
				DialTimeout: etcdDialTimeout,
			})
			if err != nil {
				log.Printf("创建etcd客户端失败，节点%s写入KV失败：%v", host, err)
			} else {
				defer etcdClient.Close() // 用完关闭客户端
				log.Printf("节点%s写入KV成功", host)
				// 步骤2：构造KV的Key和Value
				// 使用 quorum 包的全局变量获取本机的 Member ID
				log.Printf("获取到本机etcd Member ID：%d（十六进制：%x）", LocalMemberID, LocalMemberID)
			// Key格式：/quorum/conns/${etcduid}/add/${host}
			etcdKey := fmt.Sprintf("/quorum/conns/%d/add/%s", LocalMemberID, host)
			// Value设置为写入时的时间戳
			etcdValue := time.Now().Format("2006-01-02 15:04:05.000")

				// 步骤3：写入etcd（带超时控制）
				putCtx, putCancel := context.WithTimeout(ctx, etcdPutTimeout)
				defer putCancel() // 确保上下文关闭

				putResp, err := etcdClient.Put(putCtx, etcdKey, etcdValue)
				if err != nil {
					log.Printf("向etcd写入KV失败，节点%s，Key：%s，错误：%v", host, etcdKey, err)
				} else {
					log.Printf("向etcd写入KV成功，节点%s，Key：%s，etcd版本号：%d",
						host, etcdKey, putResp.Header.Revision)
					// 写入KV成功后，读取所有KV数据并显示，同时获取集群成员列表
					ReadAndDisplayQuorumKeys(context.Background())
				}
			}
		}
	}

	// ========== 构造并返回响应 ==========
	return &pb.RegisterResponse{
		Success: success,
		Message: message,
	}, nil
}

// ReadAndDisplayQuorumKeys 读取所有/quorum/conns相关的KV并显示，同时获取集群成员列表
func ReadAndDisplayQuorumKeys(ctx context.Context) {
	// 创建etcd客户端
	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints:   etcdEndpoints,
		DialTimeout: etcdDialTimeout,
	})
	if err != nil {
		log.Printf("创建etcd客户端失败，无法读取KV：%v", err)
		return
	}
	defer etcdClient.Close()

	log.Println("========== 开始读取KV数据 ==========")

	// 1. 读取所有 /quorum/conns/*/add/* 的key（过滤掉remove）
	addPrefix := "/quorum/conns/"
	addResp, err := etcdClient.Get(ctx, addPrefix, clientv3.WithPrefix())
	if err != nil {
		log.Printf("读取KV失败：%v", err)
	} else {
		// 分离add和remove类型的key，直接使用range遍历
		log.Printf("--- 找到 %d 个 /quorum/conns/* 相关的KV ---", len(addResp.Kvs))

		addCount := 0
		removeCount := 0
		for _, kv := range addResp.Kvs {
			key := string(kv.Key)
			if strings.Contains(key, "/remove/") {
				removeCount++
				log.Printf("  [remove] Key: %s, Value: %s", key, string(kv.Value))
			} else if strings.Contains(key, "/add/") {
				addCount++
				log.Printf("  [add] Key: %s, Value: %s", key, string(kv.Value))
			}
		}
		log.Printf("汇总: add类型=%d个, remove类型=%d个", addCount, removeCount)
	}

	// 3. 获取集群中所有成员的MemberID
	log.Println("--- 获取集群成员列表 ---")
	clusterResp, err := etcdClient.MemberList(ctx)
	if err != nil {
		log.Printf("获取集群成员列表失败：%v", err)
	} else {
		log.Printf("集群中共有 %d 个成员:", len(clusterResp.Members))
		for _, member := range clusterResp.Members {
			log.Printf("  MemberID: %d (十六进制: 0x%x), Name: %s, ClientURLs: %v, PeerURLs: %v",
				member.ID, member.ID, member.Name, member.ClientURLs, member.PeerURLs)
		}
	}

	log.Println("========== KV数据读取完成 ==========")

	// 分析共有连接
	AnalyzeMemberConnections(ctx, addResp.Kvs, clusterResp.Members)
}

// AnalyzeMemberConnections 分析每个成员的当前连接状态
func AnalyzeMemberConnections(ctx context.Context, kvs []*mvccpb.KeyValue, members []*etcdserverpb.Member) {
	if len(members) == 0 {
		log.Println("无可用集群成员，跳过分析")
		return
	}

	// 创建memberID到member的映射
	memberIDMap := make(map[uint64]*etcdserverpb.Member)
	for _, m := range members {
		memberIDMap[m.ID] = m
	}

	// 为每个成员维护其当前保持的连接 (host -> timestamp)
	memberConnections := make(map[uint64]map[string]time.Time)

	for _, kv := range kvs {
		key := string(kv.Key)
		value := string(kv.Value)

		// 解析key格式: /quorum/conns/{memberid}/add/{host} 或 /quorum/conns/{memberid}/remove/{host}
		parts := strings.Split(key, "/")
		if len(parts) < 5 {
			continue
		}

		// parts: ["", "quorum", "conns", "{memberid}", "{add|remove}", "{host}"]
		memberIDStr := parts[3]
		memberID, err := strconv.ParseUint(memberIDStr, 10, 64)
		if err != nil {
			continue
		}

		// 只处理集群成员相关的KV
		if _, exists := memberIDMap[memberID]; !exists {
			continue
		}

		action := parts[4] // "add" 或 "remove"
		host := parts[5]

		// 解析时间戳
		timestamp, err := time.Parse("2006-01-02 15:04:05.000", value)
		if err != nil {
			continue
		}

		// 初始化成员的连接map
		if _, exists := memberConnections[memberID]; !exists {
			memberConnections[memberID] = make(map[string]time.Time)
		}

		if action == "add" {
			// 添加连接
			memberConnections[memberID][host] = timestamp
		} else if action == "remove" {
			// 移除连接：如果存在且时间戳更新
			if existingTime, exists := memberConnections[memberID][host]; exists {
				if timestamp.After(existingTime) {
					delete(memberConnections[memberID], host)
				}
			}
		}
	}

	// 输出每个成员的当前连接
	log.Println("========== 各成员当前保持的连接 ==========")
	for memberID, conns := range memberConnections {
		log.Printf("  成员 %d: %v", memberID, conns)
	}

	// ========== 找到被所有成员都连接的quorum（交集）==========
	quorumIntersection := findQuorumIntersection(memberConnections, memberIDMap)

	// 对交集结果进行排序，并选择最健康的仲裁服务host
	if len(quorumIntersection) > 0 {
		// 按字节序排序
		sortedHosts := make([]string, 0, len(quorumIntersection))
		for host := range quorumIntersection {
			sortedHosts = append(sortedHosts, host)
		}
		sort.Strings(sortedHosts)

		// 选择排序后的第一个作为最健康的仲裁服务host
		healthyHost := sortedHosts[0]
		log.Printf("========== 仲裁服务健康分析结果 ==========")
		log.Printf("被所有成员都连接的quorum数量: %d", len(quorumIntersection))
		log.Printf("所有quorum (排序后): %v", sortedHosts)
		log.Printf("✅ 最健康的仲裁服务host: %s", healthyHost)
	} else {
		log.Printf("========== 仲裁服务健康分析结果 ==========")
		log.Printf("⚠️ 没有找到被所有成员都连接的quorum")
	}
}

// findQuorumIntersection 找到被所有成员都连接的quorum（交集）
func findQuorumIntersection(memberConnections map[uint64]map[string]time.Time, memberIDMap map[uint64]*etcdserverpb.Member) map[string]bool {
	if len(memberConnections) == 0 {
		return nil
	}

	// 首先获取所有成员都有的连接（取交集）
	// 先从第一个成员开始
	var intersection map[string]bool
	for memberID := range memberConnections {
		if intersection == nil {
			// 初始化为第一个成员的连接列表
			intersection = make(map[string]bool)
			for host := range memberConnections[memberID] {
				intersection[host] = true
			}
		} else {
			// 与后续成员的连接取交集
			currentConns := memberConnections[memberID]
			for host := range intersection {
				if _, exists := currentConns[host]; !exists {
					delete(intersection, host)
				}
			}
		}
	}

	return intersection
}

// Heartbeat 修正版：心跳处理核心逻辑
func (s *discoveryServer) Heartbeat(
	ctx context.Context,
	req *pb.HeartbeatRequest,
) (*pb.HeartbeatResponse, error) {
	host := req.ServerQuorumId // 目标节点的QuorumHost
	now := time.Now()
	// 遍历节点列表，找到匹配的节点
	for _, quorumNode := range QuorumNodes {
		// 只处理匹配的节点
		// 加锁保证并发安全（节点级锁，粒度更细）
		quorumNode.mu.Lock()
		if quorumNode.QuorumHost == host {
			// 1. 更新最后心跳时间（核心修正：只更新匹配节点）
			quorumNode.Qac.heartbeatLasttime = now
			quorumNode.Qac.heartbeatCount++
			log.Printf("✅ 收到节点[%s]心跳，更新最后心跳时间：%s, 心跳次数：%d",
				quorumNode.QuorumHost, now.Format("2006-01-02 15:04:05"), quorumNode.Qac.heartbeatCount)

			// 2. 仅当未启动心跳检查时，创建协程（避免重复创建）
			if !quorumNode.Qac.isHeartbeat {
				quorumNode.Qac.isHeartbeat = true
				// 启动心跳检查协程（传入node指针，避免闭包陷阱）
				go s.startHeartbeatChecker(quorumNode)
			}

			// 3. 节点在线，标记状态
			quorumNode.IsConnected = true
			quorumNode.IsRegistered = true
		}
		quorumNode.mu.Unlock()
	}
	// 返回响应
	return &pb.HeartbeatResponse{
		ClientEtcdId: EtcdId,
	}, nil
}

// startHeartbeatChecker 独立的心跳检查协程（解耦逻辑，避免闭包陷阱）
func (s *discoveryServer) startHeartbeatChecker(node *QuorumNode) {
	// 初始化9秒定时器
	ticker := time.NewTicker(9 * time.Second)
	node.mu.Lock()
	node.Qac.ticker = ticker // 保存定时器引用
	node.mu.Unlock()

	// 协程退出时清理资源
	defer func() {
		node.mu.Lock()
		ticker.Stop()
		node.Qac.ticker = nil
		node.Qac.isHeartbeat = false // 重置标记，下次心跳可重新启动
		node.mu.Unlock()
		log.Printf("节点[%s]心跳检查协程退出", node.QuorumHost)
	}()

	// 定时检查逻辑
	for range ticker.C {
		node.mu.Lock()
		// 计算心跳超时时间
		duration := time.Since(node.Qac.heartbeatLasttime)
		log.Printf("📌 节点[%s]心跳检查：最后心跳间隔=%.1f秒", node.QuorumHost, duration.Seconds())

		// 心跳超时（>5秒）→ 标记离线并退出协程
		if duration > 5*time.Second {
			log.Printf("⚠️ 节点[%s]心跳超时（%.1f秒>5秒），标记为离线",
				node.QuorumHost, duration.Seconds())
			// 更新节点状态
			node.IsConnected = false
			node.IsRegistered = false
			node.IsMainnode = false
			node.mu.Unlock()

			// 在这里加入写入kv的逻辑：写入 /quorum/conns/{memberid}/remove/{host}
			etcdClient, err := clientv3.New(clientv3.Config{
				Endpoints:   etcdEndpoints,
				DialTimeout: etcdDialTimeout,
			})
			if err != nil {
				log.Printf("创建etcd客户端失败，无法写入KV删除标记：%v", err)
			} else {
				defer etcdClient.Close()
			// Key格式：/quorum/conns/${memberid}/remove/${host}
			removeKey := fmt.Sprintf("/quorum/conns/%d/remove/%s", LocalMemberID, node.QuorumHost)
			// Value设置为写入时的时间戳
			removeValue := time.Now().Format("2006-01-02 15:04:05.000")

				putCtx, putCancel := context.WithTimeout(context.Background(), etcdPutTimeout)
				defer putCancel()

				putResp, err := etcdClient.Put(putCtx, removeKey, removeValue)
				if err != nil {
					log.Printf("向etcd写入KV删除标记失败，Key：%s，错误：%v", removeKey, err)
				} else {
					log.Printf("向etcd写入KV删除标记成功，Key：%s，etcd版本号：%d", removeKey, putResp.Header.Revision)
					// 写入KV成功后，读取所有KV数据并显示，同时获取集群成员列表
					ReadAndDisplayQuorumKeys(context.Background())
				}
			}

			break // 退出循环，触发defer清理定时器
		}
		node.mu.Unlock()
	}
}

