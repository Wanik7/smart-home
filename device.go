package main

import "fmt"

type Device interface {
	TurnOn()
	TurnOff()
	getName() string
	getStatus() string
	changeValue(value float64)
}

type SmartLamp struct {
	name       string
	isOn       bool
	brightness float64
}

func (sl *SmartLamp) TurnOn() {
	sl.isOn = true
}

func (sl *SmartLamp) TurnOff() {
	sl.isOn = false
}

func (sl *SmartLamp) getName() string {
	return sl.name
}

func (sl *SmartLamp) getStatus() string {
	if sl.isOn {
		return fmt.Sprintf("Lamp %s is on, brightness: %.1f", sl.name, sl.brightness)
	}
	return fmt.Sprintf("Lamp %s is off", sl.name)
}

func (sl *SmartLamp) changeValue(value float64) {
	if sl.isOn {
		sl.brightness = value
	} else {
		fmt.Println("Device is off, cannot change value")
	}
}

type SmartThermostat struct {
	name        string
	isOn        bool
	temperature float64
}

func (st *SmartThermostat) TurnOn() {
	st.isOn = true
}

func (st *SmartThermostat) TurnOff() {
	st.isOn = false
}

func (st *SmartThermostat) getName() string {
	return st.name
}

func (st *SmartThermostat) getStatus() string {
	if st.isOn {
		return fmt.Sprintf("Thermostat %s is on, temperature: %.1f", st.name, st.temperature)
	}
	return fmt.Sprintf("Thermostat %s is off", st.name)
}

func (st *SmartThermostat) changeValue(value float64) {
	if st.isOn {
		st.temperature = value
	} else {
		fmt.Println("Device is off, cannot change value")
	}
}
