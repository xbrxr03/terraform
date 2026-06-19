// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: BUSL-1.1

package views

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform/internal/command/arguments"
	"github.com/hashicorp/terraform/internal/tfdiags"
)

type StateMigrate interface {
	Log(message string, params ...any)
	Diagnostics(diags tfdiags.Diagnostics)

	LogInitMessage(code InitMessageCode, params ...any)
	PrepareMessage(code InitMessageCode, params ...any) string
}

func NewStateMigrate(viewType arguments.ViewType, view *View) StateMigrate {
	switch viewType {
	case arguments.ViewHuman:
		return &StateMigrateHuman{view: view}
	default:
		panic(fmt.Sprintf("unsupported view type: %s", viewType))
	}
}

type StateMigrateHuman struct {
	view *View
}

func (s *StateMigrateHuman) Diagnostics(diags tfdiags.Diagnostics) {
	s.view.Diagnostics(diags)
}

func (s *StateMigrateHuman) Log(message string, params ...any) {
	msg := s.view.colorize.Color(fmt.Sprintf(message, params...))
	s.view.streams.Println(msg)
}

// LogInitMessage is required to re-use provider installation messages previously defined for use only in the init command.
// This is a temporary solution to avoid duplicating messages and to allow for future refactoring of the provider installation process.
// Ideally the shared code could be made non-specific to the init command, but this would need to be done in a way to avoid breaking
// existing init command behavior, especially when consumed by HCP Terraform.
func (s *StateMigrateHuman) LogInitMessage(code InitMessageCode, params ...any) {
	msg, ok := MessageRegistry[code]
	if !ok {
		panic("missing message for InstallingProviderMessage init message code")
	}
	s.Log(msg.HumanValue, params...)
}

// PrepareMessage is required to re-use provider installation messages previously defined for use only in the init command.
// This is a temporary solution to avoid duplicating messages and to allow for future refactoring of the provider installation process.
// Ideally the shared code could be made non-specific to the init command, with multiple message registries for different subsets of events.
func (s *StateMigrateHuman) PrepareMessage(code InitMessageCode, params ...any) string {
	message, ok := MessageRegistry[code]
	if !ok {
		// display the message code as fallback if not found in the message registry
		return string(code)
	}

	if message.HumanValue == "" {
		// no need to apply colorization if the message is empty
		return message.HumanValue
	}

	return s.view.colorize.Color(strings.TrimSpace(fmt.Sprintf(message.HumanValue, params...)))
}
