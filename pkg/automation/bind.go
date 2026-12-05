// Copyright 2025, 2026 The Autogun Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package automation

import (
	"context"
	"errors"

	"github.com/Carbonfrost/autogun/pkg/model"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

// Option provides an option to the automation builder
type Option interface {
	apply(*Driver)
}

type Protocol interface { // Engine
	BindTask(model.Task) (Task, error)
	NewExecAllocator(parent context.Context, opts *AllocatorOptions) (context.Context, context.CancelFunc, error)
	NewRemoteAllocator(parent context.Context, url string, opts *AllocatorOptions) (context.Context, context.CancelFunc, error)
}

// SupportedProtocol is one of the supported binders
type SupportedProtocol int

const (
	// ProtocolChromedp is a Binder for using Chrome DevTools Protocol and headless
	// Chrome/Chromium to run the automation
	ProtocolChromedp SupportedProtocol = iota

	// ProtocolNetHttpClient is a Binder that drives a primitive, JavaScript-free
	// headless browser built on the net/http client and the golang.org/x/net/html
	// parser.
	ProtocolNetHttpClient
)

var (
	errNotSupportedProtocol   = errors.New("unsupported protocol")
	errProtocolNotImplemented = errors.New("net/http client protocol is not yet implemented")
)

// Bind converts the model into an automation driver
func Bind(m *model.Model, opts ...Option) (*Driver, error) {
	b := &Driver{
		model:     m,
		protocol:  ProtocolChromedp,
		allocator: &Allocator{},
	}
	for _, o := range opts {
		o.apply(b)
	}
	automations := map[string]*Automation{}

	var err error

	// TODO Don't eagerly build these automations; should be handled
	// within Driver.flow and possibly cache
	for _, auto := range m.Automations {
		automations[auto.Name], err = b.buildAutomation(nil, auto)
		if err != nil {
			return nil, err
		}
	}
	b.automations = automations
	return b, nil
}

func (s SupportedProtocol) BindTask(cfg model.Task) (Task, error) {
	switch s {
	case ProtocolChromedp:
		return bindTask(cfg), nil
	case ProtocolNetHttpClient:
		return nil, errProtocolNotImplemented
	default:
		return nil, errNotSupportedProtocol
	}
}

func (s SupportedProtocol) NewExecAllocator(parent context.Context, opts *AllocatorOptions) (context.Context, context.CancelFunc, error) {
	switch s {
	case ProtocolChromedp:
		if opts == nil {
			opts = &AllocatorOptions{}
		}
		opts.warnRemoteOnlyForExec()

		// Preserve the behavior of chromedp.NewContext, which applies
		// DefaultExecAllocatorOptions when the parent has no allocator,
		// then layer the caller's decomposed options on top.
		execOpts := append(
			append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...),
			opts.execOptions()...,
		)
		allocatorContext, cancelAllocator := chromedp.NewExecAllocator(parent, execOpts...)
		res, cancelInner := chromedp.NewContext(allocatorContext)
		return res, func() {
			defer cancelAllocator()
			defer cancelInner()
		}, nil
	case ProtocolNetHttpClient:
		return nil, nil, errProtocolNotImplemented
	default:
		return nil, nil, errNotSupportedProtocol
	}
}

func (s SupportedProtocol) NewRemoteAllocator(parent context.Context, url string, opts *AllocatorOptions) (context.Context, context.CancelFunc, error) {
	switch s {
	case ProtocolChromedp:
		if opts == nil {
			opts = &AllocatorOptions{}
		}
		opts.warnExecOnlyForRemote()

		allocatorContext, cancelAllocator := remote.NewAllocator(parent, url, opts.remoteOptions()...)
		res, cancelInner := chromedp.NewContext(
			allocatorContext,
		)
		return res, func() {
			defer cancelAllocator()
			defer cancelInner()
		}, nil
	default:
		return nil, nil, errNotSupportedProtocol
	}
}

func WithAllocator(v *Allocator) Option {
	return optionFunc(func(a *Driver) {
		a.allocator = v
	})
}

func WithProtocol(p Protocol) Option {
	return optionFunc(func(a *Driver) {
		a.protocol = p
	})
}

// WithLogging enables logging of a generic, human-readable description of each
// task before it runs. When disabled, the descriptive log task is omitted.
func WithLogging(v bool) Option {
	return optionFunc(func(a *Driver) {
		a.logging = v
	})
}

type optionFunc func(*Driver)

func (f optionFunc) apply(a *Driver) {
	f(a)
}
