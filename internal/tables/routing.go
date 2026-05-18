package tables

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

type RoutingTable struct {
	Table []RoutingEntry
}

type RoutingEntry struct {
	Iface       string
	Destination net.IP
	Gateway     net.IP
	Flags       uint64
	RefCnt      uint64
	Use         uint64
	Metric      uint64
	Mask        net.IP
	MTU         uint64
	Window      uint64
	IRTT        uint64
}

func NewRoutingTable() (*RoutingTable, error) {
	routingTable, err := readRoutingTable("/proc/net/route")
	if err != nil {
		return nil, err
	}

	rt := &RoutingTable{Table: routingTable}
	return rt, nil
}

func readRoutingTable(routing_table_path string) ([]RoutingEntry, error) {
	f, err := os.Open(routing_table_path)
	if err != nil {
		return nil, fmt.Errorf("cannot open %s\n", routing_table_path)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var entries []RoutingEntry
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || lineNum == 1 {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 11 {
			continue
		}

		dest, err := hexToIpV4(fields[1])
		if err != nil {
			return nil, err
		}
		gw, err := hexToIpV4(fields[2])
		if err != nil {
			return nil, err
		}
		mask, err := hexToIpV4(fields[7])
		if err != nil {
			return nil, err
		}
		flags, _ := strconv.ParseUint(fields[3], 0, 64)
		refCnt, _ := strconv.ParseUint(fields[4], 0, 64)
		use, _ := strconv.ParseUint(fields[5], 0, 64)
		metric, _ := strconv.ParseUint(fields[6], 0, 64)
		mtu, _ := strconv.ParseUint(fields[8], 0, 64)
		window, _ := strconv.ParseUint(fields[9], 0, 64)
		irtt, _ := strconv.ParseUint(fields[10], 0, 64)

		entries = append(entries, RoutingEntry{
			Iface:       fields[0],
			Destination: dest,
			Gateway:     gw,
			Flags:       flags,
			RefCnt:      refCnt,
			Use:         use,
			Metric:      metric,
			Mask:        mask,
			MTU:         mtu,
			Window:      window,
			IRTT:        irtt,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error scanning %s: %w", routing_table_path, err)
	}
	return entries, nil
}

func hexToIpV4(hexstr string) (net.IP, error) {
	u, err := strconv.ParseUint(hexstr, 16, 32)
	if err != nil {
		return nil, fmt.Errorf("Error in converting hex to IPV4: %w", err)
	}

	b0 := byte(u & 0xff)
	b1 := byte((u >> 8) & 0xff)
	b2 := byte((u >> 16) & 0xff)
	b3 := byte((u >> 24) & 0xff)

	return net.IPv4(b0, b1, b2, b3), nil
}
