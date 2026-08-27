package service

import (
	"context"

	"dataarchiving/internal/restoreclient"
)

type RestoreFetcher struct {
	client *restoreclient.Client
}

func NewRestoreFetcher(client *restoreclient.Client) *RestoreFetcher {
	return &RestoreFetcher{client: client}
}

// Fetch 用本次调用自带的 ctx 访问下游；每个恢复请求各用自己的有效时间，
// 超时后即结束，不会继承前一次请求的 ctx，也不会在超时后继续触达下游。
func (f *RestoreFetcher) Fetch(ctx context.Context, permit <-chan struct{}) error {
	return f.client.Fetch(ctx, permit)
}
