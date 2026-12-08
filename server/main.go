package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/otfabric/go-bacnet"
	"github.com/otfabric/go-bacnet/server"
	"github.com/otfabric/go-bacnet/server/object"
)

func main() {
	// 1. Create the root Device object (must have a unique Instance ID on your network)
	dev, err := object.NewDevice(object.DeviceConfig{
		Instance:   1234,
		Name:       "Virtual-AHU-Controller",
		VendorID:   999,
		VendorName: "Custom-Go-BACnet",
		ModelName:  "Go-Virtual-Device-v1",
	})
	if err != nil {
		log.Fatalf("Failed to create device: %v", err)
	}

	// 2. Create a read-only Analog Input (e.g., Supply Air Temperature)
	// Engineering Unit 62 = Degrees Celsius (64 = Degrees Fahrenheit)
	tempSensor, err := object.NewAnalogInput(object.PointConfig{
		Instance:     1,
		Name:         "Supply-Air-Temp",
		Description:  "Simulated supply air temperature sensor",
		Units:        62,
		Value:        22.5,
		COVIncrement: 0.2,
	})
	if err != nil {
		log.Fatalf("Failed to create analog input: %v", err)
	}

	// 3. Create a commandable Analog Value (e.g., Room Temperature Setpoint)
	// Setting Commandable: true enables the 16-slot BACnet Priority_Array
	tempSetpoint, err := object.NewAnalogValue(object.PointConfig{
		Instance:    1,
		Name:        "Zone-Temp-Setpoint",
		Description: "Commandable room temperature setpoint",
		Units:       62,
		Value:       21.0, // Initial Relinquish_Default
		Commandable: true,
	})
	if err != nil {
		log.Fatalf("Failed to create analog value: %v", err)
	}

	// 4. Create a commandable Binary Value (e.g., Supply Fan Command)
	fanCmd, err := object.NewBinaryValue(object.PointConfig{
		Instance:     1,
		Name:         "Supply-Fan-Cmd",
		Description:  "Commandable supply fan state",
		Active:       false,
		ActiveText:   "Running",
		InactiveText: "Stopped",
		Commandable:  true,
	})
	if err != nil {
		log.Fatalf("Failed to create binary value: %v", err)
	}

	// 5. Register all points with the Device object
	for _, pt := range []*object.Point{tempSensor, tempSetpoint, fanCmd} {
		if err := dev.Add(pt); err != nil {
			log.Fatalf("Failed to add object %s: %v", pt.Name(), err)
		}
	}

	// 6. Observe property changes (triggered by external BACnet clients OR local updates)
	cancelObserve := dev.Observe(func(c object.Change) {
		fmt.Printf("[COV/Write Event] Object %v changed properties: %v\n", c.Object, c.Properties)
	})
	defer cancelObserve()

	// 7. Start the BACnet/IP server (binds to UDP port 47808 / 0xBAC0 by default)
	srv, err := server.New(dev)
	if err != nil {
		log.Fatalf("Failed to start BACnet server: %v", err)
	}
	defer srv.Close()

	// Broadcast an initial I-Am message so scanners/BMS immediately see the device
	if err := srv.IAm(); err != nil {
		log.Printf("Warning: initial I-Am broadcast failed: %v", err)
	}
	fmt.Println("Virtual BACnet server running on UDP :47808 (Device Instance: 1234)")

	// 8. Simulate live sensor updates in the background
	// SetPresentValue automatically notifies any subscribed COV clients
	stopSim := make(chan struct{})
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		currentTemp := float32(22.5)
		for {
			select {
			case <-ticker.C:
				delta := (rand.Float32() - 0.5) * 0.6
				currentTemp += delta
				_ = tempSensor.SetPresentValue(bacnet.RealValue(currentTemp))
				fmt.Printf("[Sensor Update] Supply-Air-Temp = %.2f °C | Current Setpoint = %v\n",
					currentTemp, tempSetpoint.PresentValue())
			case <-stopSim:
				return
			}
		}
	}()

	// Wait for Ctrl+C to shut down cleanly
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	close(stopSim)
	fmt.Println("\nShutting down virtual BACnet server...")
}
