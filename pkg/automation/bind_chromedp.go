// Copyright 2025, 2026 The Autogun Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package automation

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"

	"github.com/Carbonfrost/autogun/pkg/model"
	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/device"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/gocty"
)

type usingVariableFunc = func() chromedp.Action[json.RawMessage]
type usingStringVariableFunc = func() chromedp.Action[string]

func bindTask(task model.Task) Task {
	switch t := task.(type) {
	case *model.Navigate:
		return taskThunk(func(c context.Context) (Task, error) {
			v, err := evalContext(c, t.URL)
			if err != nil {
				return nil, err
			}
			return action(chromedp.Navigate(v.AsString())), nil
		})
	case *model.NavigateForward:
		return action(chromedp.NavigateForward())
	case *model.NavigateBack:
		return action(chromedp.NavigateBack())
	case *model.WaitVisible:
		return bindSelectorSteps(queryOf[chromedp.Void](chromedp.WaitVisible, chromedp.WaitVisible, chromedp.WaitVisible, chromedp.WaitVisible, chromedp.WaitVisible), t.Selectors, t.Options)
	case *model.Click:
		return bindSelectorSteps(queryOf[chromedp.Void](chromedp.Click, chromedp.Click, chromedp.Click, chromedp.Click, chromedp.Click), t.Selectors, t.Options)
	case *model.DoubleClick:
		return bindSelectorSteps(queryOf[chromedp.Void](chromedp.DoubleClick, chromedp.DoubleClick, chromedp.DoubleClick, chromedp.DoubleClick, chromedp.DoubleClick), t.Selectors, t.Options)
	case *model.Blur:
		return bindSelectorSteps(queryOf[chromedp.Void](chromedp.Blur, chromedp.Blur, chromedp.Blur, chromedp.Blur, chromedp.Blur), t.Selectors, t.Options)
	case *model.Clear:
		return bindSelectorSteps(queryOf[chromedp.Void](chromedp.Clear, chromedp.Clear, chromedp.Clear, chromedp.Clear, chromedp.Clear), t.Selectors, t.Options)
	case *model.SendKeys:
		return taskThunk(func(c context.Context) (Task, error) {
			v, err := evalContext(c, t.Keys)
			if err != nil {
				return nil, err
			}
			keys := v.AsString()
			return bindSelectorSteps(queryWithArg[chromedp.Void](keys, chromedp.SendKeys, chromedp.SendKeys, chromedp.SendKeys, chromedp.SendKeys, chromedp.SendKeys), t.Selectors, t.Options), nil
		})
	case *model.SetValue:
		return taskThunk(func(c context.Context) (Task, error) {
			v, err := evalContext(c, t.Value)
			if err != nil {
				return nil, err
			}
			value := v.AsString()
			return bindSelectorSteps(queryWithArg[chromedp.Void](value, chromedp.SetValue, chromedp.SetValue, chromedp.SetValue, chromedp.SetValue, chromedp.SetValue), t.Selectors, t.Options), nil
		})
	case *model.Emulate:
		return taskThunk(func(c context.Context) (Task, error) {
			dev := t.Device
			if dev == nil {
				d, ok := model.LookupDevice(t.DeviceID)
				if !ok {
					return nil, fmt.Errorf("unknown device %q", t.DeviceID)
				}
				dev = &d
			}
			return action(chromedp.Emulate(bindDevice(*dev))), nil
		})
	case *model.Sleep:
		return action(chromedp.Sleep(t.Duration))
	case *model.Reload:
		return action(chromedp.Reload())
	case *model.Stop:
		return action(chromedp.Stop())
	case *model.Screenshot:
		filename := cmp.Or(t.Name, "screenshot.png")
		if len(t.Selectors) == 0 {
			return requestOutputFile(filename, chromedp.CaptureScreenshot())
		}

		q := queryOf[[]byte](chromedp.Screenshot, chromedp.Screenshot, chromedp.Screenshot, chromedp.Screenshot, chromedp.Screenshot)
		if t.Scale > 0 {
			q = queryWithArg[[]byte](t.Scale, chromedp.ScreenshotScale, chromedp.ScreenshotScale, chromedp.ScreenshotScale, chromedp.ScreenshotScale, chromedp.ScreenshotScale)
		}
		return requestOutputFile(filename, bindSelectorLast(q, t.Selectors, t.Options))

	case *model.Eval:
		return usingVariable(t.Name, func() chromedp.Action[json.RawMessage] {
			return chromedp.Evaluate[json.RawMessage](t.Script)
		})

	case *model.Title:
		return usingStringVariable(t.Name, chromedp.Title)

	case *model.InnerHTML:
		return usingStringVariable(t.Name, func() chromedp.Action[string] {
			return bindSelectorLast(queryOf[string](chromedp.InnerHTML, chromedp.InnerHTML, chromedp.InnerHTML, chromedp.InnerHTML, chromedp.InnerHTML), t.Selectors, t.Options)
		})
	case *model.StartNetworkFilter:
		return bindNetworkFilterStart(t.Network)

	case *model.StopNetworkFilter:
		return bindNetworkFilterStop()

	case *model.Version:
		return printBrowserVersion()

	default:
		panic(fmt.Errorf("unexpected task type %T", t))
	}
}

// action adapts a chromedp action to a Task, discarding its value.
func action[T any](a chromedp.Action[T]) Task {
	return TaskFunc(func(ctx context.Context) error {
		_, err := chromedp.Run(ctx, a)
		return err
	})
}

func printBrowserVersion() TaskFunc {
	return func(ctx context.Context) error {
		v, err := chromedp.CallBrowser(ctx, browser.GetVersion, cdp.Empty{})
		if err != nil {
			return err
		}
		fmt.Printf("Browser versions: %s/%s, %s, protocol=%s, js=%s\n",
			v.Product, v.Revision, v.UserAgent, v.ProtocolVersion, v.JsVersion)
		return nil
	}
}

func umarshalData(msg json.RawMessage) cty.Value {
	// TODO Additional types might occur
	m := map[string]string{}
	_ = json.Unmarshal(msg, &m)
	v, _ := gocty.ToCtyValue(m, cty.Map(cty.String))
	return v
}

type queryFuncs[T any] struct {
	search func(chromedp.Search, ...chromedp.QueryOption) chromedp.Action[T]
	css    func(chromedp.CSS, ...chromedp.QueryOption) chromedp.Action[T]
	cssAll func(chromedp.CSSAll, ...chromedp.QueryOption) chromedp.Action[T]
	id     func(chromedp.ID, ...chromedp.QueryOption) chromedp.Action[T]
	jsPath func(chromedp.JSPath, ...chromedp.QueryOption) chromedp.Action[T]
}

func queryOf[T any](
	search func(chromedp.Search, ...chromedp.QueryOption) chromedp.Action[T],
	css func(chromedp.CSS, ...chromedp.QueryOption) chromedp.Action[T],
	cssAll func(chromedp.CSSAll, ...chromedp.QueryOption) chromedp.Action[T],
	id func(chromedp.ID, ...chromedp.QueryOption) chromedp.Action[T],
	jsPath func(chromedp.JSPath, ...chromedp.QueryOption) chromedp.Action[T],
) queryFuncs[T] {
	return queryFuncs[T]{search, css, cssAll, id, jsPath}
}

func queryWithArg[T, A any](
	arg A,
	search func(chromedp.Search, A, ...chromedp.QueryOption) chromedp.Action[T],
	css func(chromedp.CSS, A, ...chromedp.QueryOption) chromedp.Action[T],
	cssAll func(chromedp.CSSAll, A, ...chromedp.QueryOption) chromedp.Action[T],
	id func(chromedp.ID, A, ...chromedp.QueryOption) chromedp.Action[T],
	jsPath func(chromedp.JSPath, A, ...chromedp.QueryOption) chromedp.Action[T],
) queryFuncs[T] {
	return queryFuncs[T]{
		search: bindArg(search, arg),
		css:    bindArg(css, arg),
		cssAll: bindArg(cssAll, arg),
		id:     bindArg(id, arg),
		jsPath: bindArg(jsPath, arg),
	}
}

func bindArg[S chromedp.Selectable, A, T any](f func(S, A, ...chromedp.QueryOption) chromedp.Action[T], arg A) func(S, ...chromedp.QueryOption) chromedp.Action[T] {
	return func(sel S, opts ...chromedp.QueryOption) chromedp.Action[T] {
		return f(sel, arg, opts...)
	}
}

func (q queryFuncs[T]) bind(s *model.Selector, opts ...chromedp.QueryOption) chromedp.Action[T] {
	switch s.By {
	case model.ByJSPath:
		return q.jsPath(chromedp.JSPath(s.Target), opts...)
	case model.ByID:
		return q.id(chromedp.ID(s.Target), opts...)
	case model.ByQuery:
		return q.css(chromedp.CSS(s.Target), opts...)
	case model.ByQueryAll:
		return q.cssAll(chromedp.CSSAll(s.Target), opts...)
	default:
		// model.BySearch and unset, which was the chromedp default
		return q.search(chromedp.Search(s.Target), opts...)
	}
}

func bindSelector[T any](q queryFuncs[T], sels []*model.Selector, options *model.Options) []chromedp.Action[T] {
	actions := make([]chromedp.Action[T], len(sels))
	for i, s := range sels {
		opts := make([]chromedp.QueryOption, 0)
		if s.On != "" {
			opts = append(opts, bindSelectorOn(s.On))
		}
		opts = append(opts, bindQueryOptions(options)...)
		actions[i] = q.bind(s, opts...)
	}
	return actions
}

func bindSelectorSteps(q queryFuncs[chromedp.Void], sels []*model.Selector, options *model.Options) Task {
	return action(chromedp.Steps(bindSelector(q, sels, options)...))
}

func bindSelectorLast[T any](q queryFuncs[T], sels []*model.Selector, options *model.Options) chromedp.Action[T] {
	actions := bindSelector(q, sels, options)
	return func(ctx context.Context, t *chromedp.Target) (res T, err error) {
		for _, a := range actions {
			if res, err = a(ctx, t); err != nil {
				return
			}
		}
		return
	}
}

func bindSelectorOn(s model.SelectorOn) chromedp.QueryOption {
	switch s {
	case model.OnReady:
		return chromedp.NodeReady
	case model.OnVisible:
		return chromedp.NodeVisible
	case model.OnNotVisible:
		return chromedp.NodeNotVisible
	case model.OnEnabled:
		return chromedp.NodeEnabled
	case model.OnSelected:
		return chromedp.NodeSelected
	case model.OnNotPresent:
		return chromedp.NodeNotPresent
	}
	return nil
}

func bindQueryOptions(opts *model.Options) (results []chromedp.QueryOption) {
	if opts == nil {
		return
	}
	if opts.RetryInterval != nil {
		results = append(results, chromedp.RetryInterval(*opts.RetryInterval))
	}
	if opts.AtLeast != nil {
		results = append(results, chromedp.AtLeast(*opts.AtLeast))
	}
	return
}

func bindDevice(dev model.Device) chromedp.Device {
	return deviceImpl(dev)
}

type deviceImpl model.Device

func (d deviceImpl) Device() device.Info {
	return device.Info{
		Name:      d.Name,
		UserAgent: d.UserAgent,
		Width:     d.Width,
		Height:    d.Height,
		Scale:     d.Scale,
		Landscape: d.Landscape,
		Mobile:    d.Mobile,
		Touch:     d.Touch,
	}
}

func requestOutputFile(name string, a chromedp.Action[[]byte]) Task {
	return TaskFunc(func(c context.Context) error {
		r := mustAutomationResult(c)
		file, err := chromedp.Run(c, a)
		if err != nil {
			return err
		}
		r.OutputFiles[name] = &file
		return nil
	})
}

func usingVariable(name string, fn usingVariableFunc) Task {
	return TaskFunc(func(c context.Context) error {
		res := mustAutomationResult(c)
		msg, err := chromedp.Run(c, fn())
		res.Outputs[name] = &msg

		evalContextFrom(c).Variables[name] = umarshalData(msg)
		return err
	})
}

func usingStringVariable(name string, fn usingStringVariableFunc) Task {
	return TaskFunc(func(c context.Context) error {
		res := mustAutomationResult(c)
		str, err := chromedp.Run(c, fn())

		var msg json.RawMessage
		msg, _ = json.Marshal(str)

		res.Outputs[name] = &msg

		v, _ := gocty.ToCtyValue(&str, cty.String)
		evalContextFrom(c).Variables[name] = v

		return err
	})
}

func tasks(t ...Task) Tasks {
	return Tasks(t)
}
