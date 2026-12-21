//go:build !linux

package osmetrics

import (
	"context"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

type Sampler struct{}

func Supported() bool                                                { return false }
func NewSampler(config.OSMetricsConfig) *Sampler                     { return &Sampler{} }
func (*Sampler) Sample(context.Context, time.Time, bool, bool) Batch { return Batch{} }
