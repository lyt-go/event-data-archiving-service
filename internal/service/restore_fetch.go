package service

import (
	"context"

	"dataarchiving/internal/restoreclient"
)

type RestoreFetcher struct {
	client     *restoreclient.Client
	requestCtx context.Context
}

func NewRestoreFetcher(client *restoreclient.Client) *RestoreFetcher {
	return &RestoreFetcher{client: client}
}

func (f *RestoreFetcher) Fetch(ctx context.Context, permit <-chan struct{}) error {
	if f.requestCtx == nil {
		f.requestCtx = ctx
	}
	return f.client.Fetch(f.requestCtx, permit)
}
