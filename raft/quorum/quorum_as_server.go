package quorum

import (
	"context"
	"log"
	"strconv"
	"time"

	pb "go.etcd.io/etcd/api/v3/quorumpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type QuorumAsServer struct {
	//节点连接
	conn *grpc.ClientConn
	//所有服务
	service pb.QuorumServiceClient
	//服务器状态
	serverStatus bool
}

func NewQuorumAsServer(quorumHost string, quorumPort int) *QuorumAsServer {
	quorumAddress := quorumHost + ":" + strconv.Itoa(quorumPort)
	conn, err := grpc.NewClient(quorumAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("❌failed to connect quorum server: %v, err: %v", quorumAddress, err)
		return nil
	}
	return &QuorumAsServer{
		conn:    conn,
		service: pb.NewQuorumServiceClient(conn),
	}
}

func (qas QuorumAsServer) GetServerStatus() bool {
	return qas.serverStatus
}
func (qas QuorumAsServer) SetServerStatus(status bool) {
	qas.serverStatus = status
}

// AcquireLock 获取锁 (对应Reserve请求)
func (qas *QuorumAsServer) AcquireLock(resourceId, clientId string) (*pb.LockResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &pb.LockRequest{
		ResourceId:   resourceId,
		ClientEtcdId: clientId,
	}

	return qas.service.AcquireLock(ctx, req)
}

// ReleaseLock 释放锁 (对应Release请求)
func (qas *QuorumAsServer) ReleaseLock(resourceId, clientId string) (*pb.LockResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &pb.LockRequest{
		ResourceId:   resourceId,
		ClientEtcdId: clientId,
	}

	return qas.service.ReleaseLock(ctx, req)
}

// etcd登录quorum节点 (对应Login请求)
func (qas *QuorumAsServer) Login(clientAddress string, clientPort string, clientId string) (*pb.LoginResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &pb.LoginRequest{
		ClientEtcdId:      clientId,
		ClientEtcdAddress: clientAddress,
		ClientEtcdPort:    clientPort,
	}

	response, err := qas.service.Login(ctx, req)
	if err != nil {
		return response, err
	}

	// 如果登录成功，将服务器状态设为true
	if response.GetSuccess() {
		qas.SetServerStatus(true)
		log.Printf("✅登录成功，服务器状态更新为在线\n")
	} else {
		log.Printf("❌登录失败，服务器状态更新为离线\n")
	}

	return response, err
}

func (qas *QuorumAsServer) Logout(clientId string) (*pb.LogoutResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := &pb.LogoutRequest{
		ClientEtcdId: clientId,
	}

	return qas.service.Logout(ctx, req)
}
