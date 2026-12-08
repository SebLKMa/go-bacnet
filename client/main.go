package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/otfabric/go-bacnet"
	"github.com/otfabric/go-bacnet/client"
)

func main() {
	// Bind to the standard BACnet/IP UDP port (47808 / 0xBAC0)
	c, err := client.New()
	//c, err := client.New(client.WithLocalAddr("0.0.0.0:0"))
	if err != nil {
		log.Fatalf("Failed to start BACnet client: %v", err)
	}
	defer c.Close()

	ctx := context.Background()

	// 1. Discover devices on the network (waits 3 seconds for I-Am responses)
	fmt.Println("Scanning for BACnet devices...")
	devices, err := c.Discover(ctx, client.DiscoveryOptions{
		Window: 3 * time.Second,
	})
	if err != nil {
		log.Fatalf("Discovery failed: %v", err)
	}

	if len(devices) == 0 {
		fmt.Println("No BACnet devices found.")
		return
	}

	// 2. Read the Object_Name property from each discovered device
	nameProp := bacnet.PropertyReference{
		Identifier: bacnet.PropertyObjectName,
	}

	for _, d := range devices {
		val, err := c.ReadProperty(ctx, d.Target(), d.DeviceID(), nameProp)
		if err != nil {
			fmt.Printf("Device %d at %s: read error: %v\n", d.Instance, d.Address, err)
			continue
		}
		fmt.Printf("Device %d at %s -> Name: %s\n", d.Instance, d.Address, val.Character.Value)
	}
}
