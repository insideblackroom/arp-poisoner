package tables

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type ArpTable struct {
	table []ARPEntry
}

type ARPEntry struct {
	IPAddr     string
	HWType     string
	Flags      string
	MACAddress string
	Mask       string
	Device     string
}

func NewArpTable() (*ArpTable, error) {
	table, err := readArpTable("/proc/net/arp")
	if err != nil {
		return nil, err
	}

	arp := &ArpTable{table: table}
	return arp, nil
}

func readArpTable(arp_table_path string) ([]ARPEntry, error) {
	f, err := os.Open(arp_table_path)
	if err != nil {
		return nil, fmt.Errorf("cannot open %s\n", arp_table_path)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	var entries []ARPEntry
	lineNum := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		lineNum++

		if lineNum == 1 || line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		entry := ARPEntry{
			IPAddr:     fields[0],
			HWType:     fields[1],
			Flags:      fields[2],
			MACAddress: fields[3],
			Mask:       fields[4],
			Device:     fields[5],
		}
		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", arp_table_path, err)
	}
	return entries, nil
}
