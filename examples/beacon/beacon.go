package main

import (
	"fmt"
	"time"

	xphttpbridgego "github.com/steveiliop56/xphttpbridge-go"
)

// This example monitors the beacon light state and logs changes to the console

const (
	// The data ref for the beacon lights state
	BeaconLightRef = "sim/cockpit/electrical/beacon_lights_on"
)

func main() {
	// Create the client configuration
	xpclientCfg := xphttpbridgego.Config{
		Address: "127.0.0.1",
		Port:    49000,
	}

	// Create the client
	xpclient := xphttpbridgego.NewClient(xpclientCfg)

	// Ping the server
	err := xpclient.Ping()

	if err != nil {
		panic(err)
	}

	// Capture initial state
	beaconState, err := getBeaconState(xpclient)

	if err != nil {
		panic(err)
	}

	if beaconState {
		fmt.Println("Initial beacon state is ON")
	} else {
		fmt.Println("Initial beacon state is OFF")
	}

	// Create a ticker and start monitoring the beacon
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		newState, err := getBeaconState(xpclient)
		if err != nil {
			panic(err)
		}
		if beaconState == newState {
			continue
		}
		// beaconState == newState can also work
		beaconState = !beaconState
		if newState {
			fmt.Println("Beacon state changed to ON")
			continue
		}
		fmt.Println("Beacon state changed to OFF")
	}
}

// Small helper function to help us get the ref status quicker
func getBeaconState(xpclient *xphttpbridgego.Client) (bool, error) {
	// Fetch the ref value
	refVal, err := xpclient.GetDataRef(BeaconLightRef)
	if err != nil {
		return false, err
	}
	// We need to convert the any value to a type
	beaconState, ok := refVal.(bool)
	if !ok {
		return false, fmt.Errorf("beacon state value is not of bool type")
	}
	return beaconState, nil
}
