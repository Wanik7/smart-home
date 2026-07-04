package main

func main() {
	lamp1 := SmartLamp{
		name:       "Lamp1",
		isOn:       false,
		brightness: 50.2,
	}

	lamp2 := SmartLamp{
		name:       "Lamp2",
		isOn:       false,
		brightness: 36.6,
	}

	thermostat1 := SmartThermostat{
		name:        "Thermostat1",
		isOn:        false,
		temperature: 20.5,
	}

	smartHome := NewSmartHome("MyHome", []Device{&lamp1, &lamp2, &thermostat1})

	smartHome.PrintReport()

	smartHome.devices["Lamp1"].TurnOn()
	smartHome.devices["Lamp1"].changeValue(100)
	smartHome.devices["Thermostat1"].TurnOn()
	smartHome.devices["Thermostat1"].changeValue(25.3)

	smartHome.PrintReport()

	smartHome.devices["Lamp1"].TurnOff()
	smartHome.devices["Lamp1"].changeValue(50)

	smartHome.devices["Lamp2"].TurnOff()
	smartHome.devices["Lamp2"].changeValue(30)

	smartHome.PrintReport()

	smartHome.TurnAllOff()

	smartHome.PrintReport()
}
