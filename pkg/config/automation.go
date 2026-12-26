// Copyright 2025 The Autogun Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package config

import (
	"github.com/hashicorp/hcl/v2"
)

type Automation struct {
	DeclRange hcl.Range
	NameRange hcl.Range
	Name      string
	Tasks     []Task
	Network   *Network
}

var (
	automationBlockSchema = &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{},
		Blocks: []hcl.BlockHeaderSchema{
			{
				Type: "navigate",
			},
			{
				Type: "navigate_forward",
			},
			{
				Type: "navigate_back",
			},
			{
				Type:       "eval",
				LabelNames: []string{"name"},
			},
			{
				Type:       "title",
				LabelNames: []string{"name"},
			},
			{
				Type:       "inner_html",
				LabelNames: []string{"name"},
			},
			{
				Type: "blur",
			},
			{
				Type: "clear",
			},
			{
				Type: "click",
			},
			{
				Type: "double_click",
			},
			{
				Type: "emulate",
			},
			{
				Type: "send_keys",
			},
			{
				Type: "set_value",
			},
			{
				Type: "wait_visible",
			},
			{
				Type:       "screenshot",
				LabelNames: []string{"name"},
			},
			{
				Type: "sleep",
			},
			{
				Type: "reload",
			},
			{
				Type: "stop",
			},
			{
				Type: "version",
			},
		},
	}

	mappingTaskBlocks = blockMapping[Task]{
		"blur":             taskMapping(decodeBlurBlock),
		"clear":            taskMapping(decodeClearBlock),
		"click":            taskMapping(decodeClickBlock),
		"double_click":     taskMapping(decodeDoubleClickBlock),
		"emulate":          taskMapping(decodeEmulateBlock),
		"eval":             taskMapping(decodeEvalBlock),
		"inner_html":       taskMapping(decodeInnerHTMLBlock),
		"navigate":         taskMapping(decodeNavigateBlock),
		"navigate_back":    taskMapping(decodeNavigateBackBlock),
		"navigate_forward": taskMapping(decodeNavigateForwardBlock),
		"screenshot":       taskMapping(decodeScreenshotBlock),
		"send_keys":        taskMapping(decodeSendKeysBlock),
		"set_value":        taskMapping(decodeSetValueBlock),
		"reload":           taskMapping(decodeReloadBlock),
		"sleep":            taskMapping(decodeSleepBlock),
		"stop":             taskMapping(decodeStopBlock),
		"title":            taskMapping(decodeTitleBlock),
		"wait_visible":     taskMapping(decodeWaitVisibleBlock),
		"version":          taskMapping(decodeVersionBlock),
	}
)

func decodeAutomationBlock(block *hcl.Block) (*Automation, hcl.Diagnostics) {
	f := new(Automation)
	return reduceTask(
		f,
		block,
		supportsDeclRange(&f.DeclRange),
		supportsOptionalLabel(&f.Name, &f.NameRange),
		supportsPartialContentSchema(
			automationBlockSchema,
			appendsTo(&f.Tasks, mappingTaskBlocks),
		),
		supportsPartialContentSchema(
			automationNetworkSchema,
			withNetworkBlock(&f.Network),
		),
	)
}
