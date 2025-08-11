package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path"
	"slices"
	"sync"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// тут вы пишете код
// обращаю ваше внимание - в этом задании запрещены глобальные переменные

type SafeArr[T any] struct {
	val []T
	sync.RWMutex
}

type Stats struct {
	ByConsumer map[string]uint64
	ByMethod   map[string]uint64
}

type AdminHandler struct {
	UnimplementedAdminServer
	logChan SafeArr[chan *Event]
	stat    map[string]*Stats
	statMu  sync.RWMutex
}

func (s *AdminHandler) Logging(req *Nothing, res grpc.ServerStreamingServer[Event]) error {
	ch := make(chan *Event)

	s.logChan.Lock()
	s.logChan.val = append(s.logChan.val, ch)
	s.logChan.Unlock()

	for el := range ch {
		err := res.Send(el)
		if err != nil && status.Code(err) != codes.Canceled {
			return err
		}
	}
	return nil
}

func (s *AdminHandler) Statistics(interval *StatInterval, res grpc.ServerStreamingServer[Stat]) error {
	ticker := time.NewTicker(time.Duration(interval.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	key := time.Now().String()
	s.statMu.Lock()
	s.stat[key] = &Stats{ByConsumer: map[string]uint64{}, ByMethod: map[string]uint64{}}
	s.statMu.Unlock()

	for range ticker.C {
		s.statMu.Lock()
		if stat, ok := s.stat[key]; ok {
			err := res.Send(&Stat{ByMethod: stat.ByMethod, ByConsumer: stat.ByConsumer})
			if err != nil {
				return err
			}
		}
		s.stat[key] = &Stats{ByConsumer: map[string]uint64{}, ByMethod: map[string]uint64{}}
		s.statMu.Unlock()
	}
	return nil
}

func (s *AdminHandler) UpdateStat(method string, consumer string) {
	s.statMu.RLock()
	defer s.statMu.RUnlock()
	for _, v := range s.stat {
		v.ByConsumer[consumer]++
		v.ByMethod[method]++
	}
}

func (s *AdminHandler) SendEveryone(ctx context.Context, e *Event) {
	s.logChan.Lock()
	defer s.logChan.Unlock()
	for _, ch := range s.logChan.val {
		go func(ch chan *Event) {
			select {
			case <-ctx.Done():
			case ch <- e:
			}
		}(ch)
	}
}

type BizHandler struct {
	UnimplementedBizServer
}

func (s *BizHandler) Check(context.Context, *Nothing) (*Nothing, error) {
	return nil, nil
}

func (s *BizHandler) Add(context.Context, *Nothing) (*Nothing, error) {
	return nil, nil
}

func (s *BizHandler) Test(context.Context, *Nothing) (*Nothing, error) {
	return nil, nil
}

func CheckAuth(ctx context.Context, routes map[string][]string, method string) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "authentication required")
	}
	consumersRequired := []string{}

	for k, routes := range routes {
		for _, route := range routes {
			ok, err := path.Match(route, method)
			if err != nil {
				return "", fmt.Errorf("info.FullMethod path error")
			}
			if ok {
				consumersRequired = append(consumersRequired, k)
			}
		}
	}

	k, ok := md["consumer"]
	if !ok || len(consumersRequired) == 0 || !slices.Contains(consumersRequired, k[0]) {
		return "", status.Error(codes.Unauthenticated, "authentication required")
	}
	return k[0], nil
}

func StartMyMicroservice(ctx context.Context, listenAddr string, routesRaw string) (err error) {
	routes := make(map[string][]string)
	err = json.Unmarshal([]byte(routesRaw), &routes)
	if err != nil {
		return fmt.Errorf("Unmarshal routesRaw err")
	}

	done := make(chan os.Signal, 1)
	adminHandler := &AdminHandler{logChan: SafeArr[chan *Event]{val: make([]chan *Event, 10)}, stat: map[string]*Stats{}}

	s := grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		consumer, err := CheckAuth(ctx, routes, info.FullMethod)
		if err != nil {
			return nil, err
		}

		p, ok := peer.FromContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unknown, "failed to get peer info")
		}
		if p.Addr == net.Addr(nil) {
			return nil, status.Error(codes.Unknown, "no remote address")
		}

		adminHandler.UpdateStat(info.FullMethod, consumer)
		adminHandler.SendEveryone(ctx, &Event{Method: info.FullMethod, Consumer: consumer, Host: p.Addr.String()})

		return handler(ctx, req)
	}), grpc.StreamInterceptor(func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx := ss.Context()
		consumer, err := CheckAuth(ctx, routes, info.FullMethod)
		if err != nil {
			return err
		}

		p, ok := peer.FromContext(ctx)
		if !ok {
			return status.Error(codes.Unknown, "failed to get peer info")
		}

		if p.Addr == net.Addr(nil) {
			return status.Error(codes.Unknown, "no remote address")
		}

		adminHandler.UpdateStat(info.FullMethod, consumer)
		adminHandler.SendEveryone(ctx, &Event{Method: info.FullMethod, Consumer: consumer, Host: p.Addr.String()})

		return handler(srv, ss)
	}))

	RegisterAdminServer(s, adminHandler)
	RegisterBizServer(s, &BizHandler{})

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		listener, err := net.Listen("tcp", listenAddr)
		if err != nil {
			log.Println(err, "listen")
			close(done)
			return
		}
		if err := s.Serve(listener); err != nil {
			log.Println(err, "listen")
			close(done)
		}
	}()

	go func() {
		select {
		case <-done:
			s.GracefulStop()
		case <-ctx.Done():
			s.GracefulStop()
		}
	}()

	return nil
}
