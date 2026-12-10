package api

import (
	"fmt"
	"net/http"

	"github.com/shirou/gopsutil/v4/mem"
)

type capacity struct {
	TotalMB     int `json:"total_mb"`
	ReservedMB  int `json:"reserved_mb"`
	AllocatedMB int `json:"allocated_mb"`
	AvailableMB int `json:"available_mb"`
}

func (a *API) capacity(excludeID string) (capacity, error) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return capacity{}, err
	}
	total := int(vm.Total / 1024 / 1024)
	reserved := 1024
	if total < 2048 {
		reserved = 256
	}
	servers, err := a.store.ListServers()
	if err != nil {
		return capacity{}, err
	}
	allocated := 0
	for _, sv := range servers {
		if sv.ID != excludeID {
			allocated += sv.RamMB
		}
	}
	available := total - reserved - allocated
	if available < 0 {
		available = 0
	}
	return capacity{
		TotalMB:     total,
		ReservedMB:  reserved,
		AllocatedMB: allocated,
		AvailableMB: available,
	}, nil
}

func (a *API) checkRAM(excludeID string, requested int) error {
	cap, err := a.capacity(excludeID)
	if err != nil {
		return err
	}
	if requested > cap.AvailableMB {
		return fmt.Errorf("not enough ram: %d mb available", cap.AvailableMB)
	}
	return nil
}

func (a *API) getCapacity(w http.ResponseWriter, r *http.Request) {
	cap, err := a.capacity(r.URL.Query().Get("exclude"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cap)
}
