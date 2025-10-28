// Copyright 2025 qinyun <qinyun_77@163.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/qyzzzy/onexstack/miniblog. The professional
// version of this repository is https://github.com/qyzzzy/onexstack-miniblog.git.

package grpc

import (
	"context"
	"time"

	"github.com/onexstack/miniblog/internal/pkg/log"
	apiv1 "github.com/onexstack/miniblog/pkg/api/apiserver/v1"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

// Healthz 服务健康检查.
func (h *Handler) Healthz(ctx context.Context, rq *emptypb.Empty) (*apiv1.HealthzResponse, error) {
	log.W(ctx).Infow("Healthz handler is called", "method", "Healthz", "status", "healthy")
	return &apiv1.HealthzResponse{
		Status:    apiv1.ServiceStatus_Healthy,
		Timestamp: time.Now().Format(time.DateTime),
	}, nil
}
