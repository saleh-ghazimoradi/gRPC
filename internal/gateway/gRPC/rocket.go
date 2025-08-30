package gRPC

import (
	"context"
	"errors"
	"github.com/saleh-ghazimoradi/gRPC/internal/dto"
	"github.com/saleh-ghazimoradi/gRPC/internal/gateway/proto"
	"github.com/saleh-ghazimoradi/gRPC/internal/service"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"net"
)

type GRPCHandler struct {
	service service.RocketService
	proto.UnimplementedRocketServiceServer
}

func (g *GRPCHandler) GetRocket(ctx context.Context, req *proto.GetRocketRequest) (*proto.GetRocketResponse, error) {
	log.Printf("GetRocket gRPC Endpoint Hit: id=%s", req.Id)
	if _, err := bson.ObjectIDFromHex(req.Id); err != nil {
		log.Printf("Invalid ObjectID: %s", req.Id)
		return nil, status.Error(codes.InvalidArgument, "invalid rocket ID")
	}
	rocket, err := g.service.GetRocketById(ctx, req.Id)
	if err != nil {
		log.Printf("GetRocket failed: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to get rocket: %v", err)
	}
	if rocket == nil {
		log.Printf("GetRocket: rocket not found for id=%s", req.Id)
		return nil, status.Error(codes.NotFound, "rocket not found")
	}
	return &proto.GetRocketResponse{
		Rocket: &proto.Rocket{
			Id:      rocket.ID.Hex(),
			Name:    rocket.Name,
			Type:    rocket.Type,
			Flights: int32(rocket.Flights),
		},
	}, nil
}

func (g *GRPCHandler) CreateRocket(ctx context.Context, req *proto.CreateRocketRequest) (*proto.CreateRocketResponse, error) {
	log.Printf("CreateRocket gRPC Endpoint Hit: name=%s, type=%s, flights=%d", req.Name, req.Type, req.Flights)
	rocket, err := g.service.CreateRocket(ctx, &dto.Rocket{
		Name:    req.Name,
		Type:    req.Type,
		Flights: int(req.Flights),
	})
	if err != nil {
		log.Printf("CreateRocket failed: %v", err)
		if err.Error() == "name cannot be empty" || err.Error() == "flights cannot be negative" {
			return nil, status.Errorf(codes.InvalidArgument, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "failed to create rocket: %v", err)
	}
	return &proto.CreateRocketResponse{
		Rocket: &proto.Rocket{
			Id:      rocket.ID.Hex(),
			Name:    rocket.Name,
			Type:    rocket.Type,
			Flights: int32(rocket.Flights),
		},
	}, nil
}

func (g *GRPCHandler) DeleteRocket(ctx context.Context, req *proto.DeleteRocketRequest) (*proto.DeleteRocketResponse, error) {
	log.Printf("DeleteRocket gRPC Endpoint Hit: id=%s", req.Id)
	if _, err := bson.ObjectIDFromHex(req.Id); err != nil {
		log.Printf("Invalid ObjectID: %s", req.Id)
		return nil, status.Error(codes.InvalidArgument, "invalid rocket ID")
	}
	err := g.service.DeleteRocket(ctx, req.Id)
	if err != nil {
		log.Printf("DeleteRocket failed: %v", err)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, status.Error(codes.NotFound, "rocket not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to delete rocket: %v", err)
	}
	return &proto.DeleteRocketResponse{
		Status: "Deleted successfully",
	}, nil
}

func (g *GRPCHandler) Serve() error {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Printf("failed to listen: %v", err)
		return err
	}
	grpcServer := grpc.NewServer()
	proto.RegisterRocketServiceServer(grpcServer, g)
	if err := grpcServer.Serve(lis); err != nil {
		log.Printf("failed to serve: %v", err)
		return err
	}
	return nil
}

func NewGRPCHandler(service service.RocketService) *GRPCHandler {
	return &GRPCHandler{
		service: service,
	}
}
