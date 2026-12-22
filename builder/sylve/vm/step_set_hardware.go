// SPDX-License-Identifier: BSD-2-Clause
// Copyright (c) 2026, Timo Pallach (timo@pallach.de).

package vm

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/xoro/packer-plugin-sylve/internal/client"
)

// StepSetHardware gives the clone the configured CPU topology, its pinning and its
// memory (cpu_sockets, cpu_cores, cpu_threads, cpu_pinning, ram) before its first
// real start: a template's size suits what it was built for, a clone may need less
// or more -- and Sylve keeps no pinning in a template.
//
// It runs after StepFixNIC, which leaves the clone's libvirt domain shut off --
// Sylve changes hardware only then. A part left unset keeps the template's
// value; nothing is sent when nothing changes (Sylve answers an unchanged size
// with an error, no_changes_detected).
type StepSetHardware struct {
	Config *Config
}

// Run reads the clone's current size and changes what differs.
func (s *StepSetHardware) Run(_ context.Context, state multistep.StateBag) multistep.StepAction {
	cfg := s.Config
	if cfg.CPUSockets == 0 && cfg.CPUCores == 0 && cfg.CPUThreads == 0 && len(cfg.CPUPinning) == 0 && cfg.RAM == 0 {
		return multistep.ActionContinue
	}
	ui := state.Get("ui").(packersdk.Ui)
	rid, _ := state.Get("vm_rid").(uint)
	c := client.New(cfg.SylveURL, cfg.SylveToken, cfg.TLSSkipVerify)
	halt := func(err error) multistep.StepAction {
		err = fmt.Errorf("set the VM's hardware: %w", err)
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	vm, err := c.GetVMByRID(rid)
	if err != nil {
		return halt(err)
	}
	sockets, cores, threads := orKeep(cfg.CPUSockets, vm.CPUSockets), orKeep(cfg.CPUCores, vm.CPUCores),
		orKeep(cfg.CPUThreads, vm.CPUThreads)
	// A clone has no pinning (Sylve keeps none in a template): asked for, it is always a change.
	var pinning []client.CPUPinning
	if len(cfg.CPUPinning) > 0 {
		pinning = []client.CPUPinning{{Socket: 0, Cores: cfg.CPUPinning}}
	}
	if sockets != vm.CPUSockets || cores != vm.CPUCores || threads != vm.CPUThreads || pinning != nil {
		ui.Say(fmt.Sprintf("Setting the VM's CPUs: %d socket(s) x %d core(s) x %d thread(s), pinned to host CPUs %v "+
			"(template: %d x %d x %d)", sockets, cores, threads, cfg.CPUPinning, vm.CPUSockets, vm.CPUCores, vm.CPUThreads))
		if err := c.ModifyVMCPU(rid, sockets, cores, threads, pinning); err != nil {
			return halt(err)
		}
	}
	if ram := cfg.RAM * 1024 * 1024; cfg.RAM > 0 && ram != vm.RAM {
		ui.Say(fmt.Sprintf("Setting the VM's memory: %d MiB (template: %d MiB)", cfg.RAM, vm.RAM/(1024*1024)))
		if err := c.ModifyVMRAM(rid, ram); err != nil {
			return halt(err)
		}
	}
	return multistep.ActionContinue
}

// Cleanup does nothing: the VM's deletion (StepDeleteVM) takes its hardware with it.
func (s *StepSetHardware) Cleanup(_ multistep.StateBag) {}

// orKeep is the configured value, or the current one when it is unset (0).
func orKeep(configured, current int) int {
	if configured == 0 {
		return current
	}
	return configured
}
