// SPDX-License-Identifier: BSD-2-Clause
// Copyright (c) 2026, Timo Pallach (timo@pallach.de).

package vm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/xoro/packer-plugin-sylve/internal/client"
)

// hardwareServer is a Sylve whose VM 5 has the template's 1 x 4 x 1 CPUs and 4 GiB; it
// records the hardware requests and fails the paths named in failing.
func hardwareServer(t *testing.T, failing ...string) (*httptest.Server, *[]string) {
	t.Helper()
	var calls []string
	fails := func(path string) bool {
		for _, f := range failing {
			if f == path {
				return true
			}
		}
		return false
	}
	reply := func(w http.ResponseWriter, v interface{}) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/vm/5", func(w http.ResponseWriter, r *http.Request) {
		if fails(r.URL.Path) {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		reply(w, client.APIResponse[client.VM]{Status: "success", Data: client.VM{
			RID: 5, CPUSockets: 1, CPUCores: 4, CPUThreads: 1, RAM: 4096 * 1024 * 1024,
		}})
	})
	for _, path := range []string{"/api/vm/5/hardware/cpu", "/api/vm/5/hardware/ram"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			body := map[string]interface{}{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			b, _ := json.Marshal(body)
			calls = append(calls, r.Method+" "+r.URL.Path+" "+string(b))
			if fails(r.URL.Path) {
				http.Error(w, `{"status":"error","error":"domain_state_not_shutoff: 5"}`, http.StatusBadRequest)
				return
			}
			reply(w, client.APIResponse[interface{}]{Status: "success"})
		})
	}
	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	return srv, &calls
}

func runSetHardware(t *testing.T, srv *httptest.Server, cfg Config) (multistep.StepAction, multistep.StateBag) {
	t.Helper()
	cfg.SylveURL, cfg.TLSSkipVerify = srv.URL, true
	state := newTestState(t)
	state.Put("vm_rid", uint(5))
	return (&StepSetHardware{Config: &cfg}).Run(context.Background(), state), state
}

func TestStepSetHardware_NothingConfiguredAsksNothing(t *testing.T) {
	state := newTestState(t)
	// No server: a request would fail the step.
	step := &StepSetHardware{Config: &Config{SylveURL: "https://127.0.0.1:1"}}
	if action := step.Run(context.Background(), state); action != multistep.ActionContinue {
		t.Fatalf("action = %v, want continue", action)
	}
	step.Cleanup(state)
}

func TestStepSetHardware_SetsWhatDiffers_KeepsTheRest(t *testing.T) {
	srv, calls := hardwareServer(t)
	// Cores and RAM set; sockets and threads the template's.
	action, _ := runSetHardware(t, srv, Config{CPUCores: 1, RAM: 1024})
	if action != multistep.ActionContinue {
		t.Fatalf("action = %v, want continue", action)
	}
	want := []string{
		`PUT /api/vm/5/hardware/cpu {"cpuCores":1,"cpuPinning":[],"cpuSockets":1,"cpuThreads":1}`,
		`PUT /api/vm/5/hardware/ram {"ram":1073741824}`,
	}
	if strings.Join(*calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls =\n%s\nwant\n%s", strings.Join(*calls, "\n"), strings.Join(want, "\n"))
	}
}

func TestStepSetHardware_TheTemplatesSizeSendsNothing(t *testing.T) {
	srv, calls := hardwareServer(t)
	action, _ := runSetHardware(t, srv, Config{CPUSockets: 1, CPUCores: 4, CPUThreads: 1, RAM: 4096})
	if action != multistep.ActionContinue || len(*calls) != 0 {
		t.Fatalf("action = %v, calls = %v; want continue and none (Sylve refuses no change)", action, *calls)
	}
}

func TestStepSetHardware_OnlyRAM(t *testing.T) {
	srv, calls := hardwareServer(t)
	if action, _ := runSetHardware(t, srv, Config{RAM: 2048}); action != multistep.ActionContinue {
		t.Fatalf("action = %v, want continue", action)
	}
	if len(*calls) != 1 || !strings.HasPrefix((*calls)[0], "PUT /api/vm/5/hardware/ram") {
		t.Errorf("calls = %v, want the RAM's alone", *calls)
	}
}

func TestStepSetHardware_Failures(t *testing.T) {
	for _, failing := range []string{"/api/vm/5", "/api/vm/5/hardware/cpu", "/api/vm/5/hardware/ram"} {
		t.Run(failing, func(t *testing.T) {
			srv, _ := hardwareServer(t, failing)
			action, state := runSetHardware(t, srv, Config{CPUCores: 2, RAM: 1024})
			if action != multistep.ActionHalt {
				t.Fatalf("action = %v, want halt", action)
			}
			if err, _ := state.Get("error").(error); err == nil || !strings.Contains(err.Error(), "set the VM's hardware") {
				t.Errorf("error = %v, want one saying the hardware was not set", err)
			}
		})
	}
}

// The pinning asked for is always sent -- a clone has none (Sylve keeps none in a template) --, with the
// template's topology where none is set.
func TestStepSetHardware_PinsTheTemplatesTopology(t *testing.T) {
	srv, calls := hardwareServer(t)
	action, _ := runSetHardware(t, srv, Config{CPUPinning: []int{4, 5, 6, 7}})
	if action != multistep.ActionContinue {
		t.Fatalf("action = %v, want continue", action)
	}
	want := `PUT /api/vm/5/hardware/cpu {"cpuCores":4,"cpuPinning":[{"cores":[4,5,6,7],"socket":0}],"cpuSockets":1,"cpuThreads":1}`
	if strings.Join(*calls, "\n") != want {
		t.Errorf("calls =\n%s\nwant\n%s", strings.Join(*calls, "\n"), want)
	}
}
