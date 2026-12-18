package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP 监听地址")
	root := flag.String("root", ".", "wiki 工作区根目录（包含 wiki/ 的目录）")
	flag.Parse()

	store, err := NewStore(*root)
	if err != nil {
		log.Fatalf("初始化只读存储失败：%v", err)
	}
	defer store.Close()

	server, err := NewServer(store)
	if err != nil {
		log.Fatalf("初始化服务失败：%v", err)
	}

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	log.Printf("只读 wiki 服务已启动：http://%s（根目录 %s）", *addr, store.rootDir)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("服务异常退出：%v", err)
	}
}
