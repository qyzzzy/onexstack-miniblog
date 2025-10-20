// Copyright 2025 qinyun <qinyun_77@163.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/qyzzzy/onexstack/miniblog. The professional
// version of this repository is https://github.com/qyzzzy/onexstack-miniblog.git.

package server

import (
	"context"
	"net/http"
)

// Server 定义了服务器接口，包含启动和优雅停止服务器的方法
type Server interface {
	// RunOrDie 启动服务器并阻塞运行，如果启动失败则程序退出
	// 该方法会一直运行直到收到停止信号或发生致命错误
	RunOrDie()

	// GracefulStop 优雅地停止服务器
	// ctx: 用于控制停止操作的上下文，可以设置超时或取消操作
	GracefulStop(ctx context.Context)
}

func protocolName(server *http.Server) string {
	if server.TLSConfig != nil {
		return "https"
	}
	return "http"
}
