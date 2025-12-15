package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	pciRoot := "/sys/bus/pci/devices/"
	ToBeChecked := [...]string{"vendor", "device", "class", "resource", "irq"}

	deviceDirs, err := os.ReadDir(pciRoot)
	if err != nil {
		fmt.Printf("Error reading %s: %v\n", pciRoot, err)
		return
	}

	for _, dir := range deviceDirs {
		pciAddress := dir.Name()

		for _, field := range ToBeChecked {
			fieldID, err := os.ReadFile(filepath.Join(pciRoot, pciAddress, field))
			if err != nil {
				fmt.Printf("Unable to get field(%s) ID %s: %v\n", field, fieldID, err)
				continue
			}

			fmt.Printf("PCI Device at %s: field(%s) ID %s\n", pciAddress, field, fieldID)

		}

	}
}
