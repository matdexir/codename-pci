package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Subsystem struct {
	VendorID string
	DeviceID string
	Name     string
}

type Device struct {
	ID        string
	Name      string
	Subsystem map[string]Subsystem
}

type Vendor struct {
	ID      string
	Name    string
	Devices map[string]Device
}

func ParsePCIIDs(path string) (map[string]Vendor, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	vendors := make(map[string]Vendor)

	var currentVendor *Vendor
	var currentDevice *Device

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}

		tabs := 0
		for tabs < len(line) && line[tabs] == '\t' {
			tabs++
		}

		content := strings.TrimLeft(line, "\t")
		fields := strings.Fields(content)

		if len(fields) < 2 {
			fmt.Printf("Skipping: %q\n", fields)
			continue
		}

		switch tabs {
		case 0: // Vendor entry
			id := strings.ToLower(fields[0])
			name := strings.Join(fields[1:], " ")

			v := Vendor{
				ID:      id,
				Name:    name,
				Devices: make(map[string]Device),
			}
			vendors[id] = v

			tempVendor := vendors[id]
			currentVendor = &tempVendor
			currentDevice = nil

		case 1: // Device entry
			if currentVendor == nil {
				fmt.Printf("Why are we seeing a device without a Vendor...: %s\n", fields)
				continue
			}

			id := strings.ToLower(fields[0])
			name := strings.Join(fields[1:], " ")

			d := Device{
				ID:        id,
				Name:      name,
				Subsystem: make(map[string]Subsystem),
			}

			v := *currentVendor
			v.Devices[id] = d
			vendors[currentVendor.ID] = v

			tempVendor := vendors[currentVendor.ID]
			tempDevice := tempVendor.Devices[id]
			currentDevice = &tempDevice

		case 2: // Subsystem entry
			if currentVendor == nil || currentDevice == nil || len(fields) < 3 {
				fmt.Printf("Yeah idk what's happening: %s\n", fields)
				continue
			}
			subVendor := strings.ToLower(fields[0])
			subDevice := strings.ToLower(fields[1])
			name := strings.Join(fields[2:], " ")

			key := subVendor + ":" + subDevice
			s := Subsystem{
				VendorID: subVendor,
				DeviceID: subDevice,
				Name:     name,
			}

			d := *currentDevice
			d.Subsystem[key] = s

			v := *currentVendor
			v.Devices[currentDevice.ID] = d
			vendors[currentVendor.ID] = v
		}
	}
	return vendors, scanner.Err()
}

// --- main function ---

func main() {
	pciRoot := "/sys/bus/pci/devices/"
	pciIDFile := "/usr/share/misc/pci.ids"
	// ToBeChecked := [...]string{"vendor", "device"}

	deviceDirs, err := os.ReadDir(pciRoot)
	if err != nil {
		fmt.Printf("Error reading %s: %v\n", pciRoot, err)
		return
	}

	vendors, err := ParsePCIIDs(pciIDFile)
	if err != nil {
		fmt.Printf("Error reading pci.ids: %v\n", err)
		return
	}

	fmt.Printf("Found %d unique vendor IDs in pci.ids\n\n", len(vendors))

	for _, dir := range deviceDirs {
		pciAddress := dir.Name()

		// Read the vendor ID for the current PCI device
		vendorIDPath := filepath.Join(pciRoot, pciAddress, "vendor")
		vendorIDBytes, err := os.ReadFile(vendorIDPath)
		if err != nil {
			fmt.Printf("Unable to read vendor ID for %s: %v\n", pciAddress, err)
			continue
		}

		// Clean up the ID: remove "0x", newline, and convert to lowercase for map lookup
		rawVendorID := strings.TrimSpace(string(vendorIDBytes))
		cleanedVendorID := strings.TrimPrefix(strings.ToLower(rawVendorID), "0x")

		vendor, foundVendor := vendors[cleanedVendorID]
		if !foundVendor {
			fmt.Printf("PCI Device at %s: Vendor ID %s (%s) not found in pci.ids\n", pciAddress, rawVendorID, cleanedVendorID)
			continue
		}

		// Read the device ID for the current PCI device
		deviceIDPath := filepath.Join(pciRoot, pciAddress, "device")
		deviceIDBytes, err := os.ReadFile(deviceIDPath)
		if err != nil {
			fmt.Printf("Unable to read device ID for %s: %v\n", pciAddress, err)
			// Continue, but we at least have the vendor name
			continue
		}

		// Clean up the Device ID
		rawDeviceID := strings.TrimSpace(string(deviceIDBytes))
		cleanedDeviceID := strings.TrimPrefix(strings.ToLower(rawDeviceID), "0x")

		device, foundDevice := vendor.Devices[cleanedDeviceID]
		deviceInfo := ""
		if foundDevice {
			deviceInfo = fmt.Sprintf("Device: %s (%s)", device.Name, cleanedDeviceID)
		} else {
			deviceInfo = fmt.Sprintf("Device ID %s (%s) not found in vendor list", rawDeviceID, cleanedDeviceID)
		}

		// Print the final result for the current device
		fmt.Printf("PCI Device %s:\n", pciAddress)
		fmt.Printf("  Vendor: %s (%s)\n", vendor.Name, cleanedVendorID)
		fmt.Printf("  %s\n", deviceInfo)
		fmt.Println("---")

	}
}
