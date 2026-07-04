package main

import "fmt"

type SmartHome struct {
	name    string
	devices map[string]Device
}

func NewSmartHome(name string, devices []Device) *SmartHome {
	deviceMap := make(map[string]Device)
	for _, device := range devices {
		deviceMap[device.getName()] = device
	}

	return &SmartHome{
		name:    name,
		devices: deviceMap,
	}
}

func (sm *SmartHome) AddDevice(d Device) {
	sm.devices[d.getName()] = d
}

func (sm *SmartHome) RemoveDevice(d Device) {
	delete(sm.devices, d.getName())
}

func (sm *SmartHome) PrintReport() {
	for _, device := range sm.devices {
		fmt.Println(device.getStatus())
	}
	fmt.Println("----------------------------")
}

func (sm *SmartHome) TurnAllOff() {
	for _, device := range sm.devices {
		device.TurnOff()
	}
}
