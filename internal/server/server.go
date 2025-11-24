package server

import (
	"context"

	pb "github.com/anmho/gokey/gen/proto/kvstore/v1"
	"github.com/anmho/gokey/gen/proto/kvstore/v1/kvstorev1connect"
	"github.com/cockroachdb/pebble"
)

var _ kvstorev1connect.KeyValueStoreServiceHandler = (*KeyValueServer)(nil)

type KeyValueServer struct {
	db *pebble.DB
	keys map[string]interface{}
}

func New(db *pebble.DB) *KeyValueServer {
	return &KeyValueServer{
		db: db,
		keys: map[string]interface{}{},
	}
}

// Delete implements kvstorev1connect.KeyValueStoreServiceHandler.
func (s *KeyValueServer) Delete(c context.Context, request *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	keyBytes := []byte(request.GetKey())
	err := s.db.Delete(keyBytes, &pebble.WriteOptions{})
	if err != nil {
		return nil, err
	}
	return &pb.DeleteResponse{
		Success: true,
		Found:   true,
	}, nil
}

// Get implements kvstorev1connect.KeyValueStoreServiceHandler.
func (s *KeyValueServer) Get(c context.Context, r *pb.GetRequest) (*pb.GetResponse, error) {
	v, _, err := s.db.Get([]byte(r.GetKey()))
	if err != nil {
		return nil, err
	}


	return &pb.GetResponse{
		Value: string(v),
		Found: true,
	}, nil
}

// ListKeys implements kvstorev1connect.KeyValueStoreServiceHandler.
func (s *KeyValueServer) ListKeys(c context.Context, r *pb.ListKeysRequest) (*pb.ListKeysResponse, error) {
	keyList := []string{}
	for key := range s.keys {
		keyList = append(keyList, key)
	}

	return &pb.ListKeysResponse{
		Keys: keyList,
	}, nil
}

// Set implements kvstorev1connect.KeyValueStoreServiceHandler.
func (s *KeyValueServer) Set(c context.Context, r *pb.SetRequest) (*pb.SetResponse, error) {
	err := s.db.Set([]byte(r.Key), []byte(r.Value), &pebble.WriteOptions{})
	if err != nil {
		return nil, err
	}

	return &pb.SetResponse{
		Success: true,
	}, nil
}
