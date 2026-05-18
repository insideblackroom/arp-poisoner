package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/fatih/color"
	"github.com/insideblackroom/arp-poisoner/internal/tables"
	"github.com/spf13/cobra"
)

var (
	Version   = "1.0.0"
	target_ip = ""
	green     = color.New(color.FgGreen).SprintFunc()
	red       = color.New(color.FgRed).SprintFunc()
	yellow    = color.New(color.FgYellow).SprintFunc()
)

var mainCmd = &cobra.Command{
	Use:     "arpoison",
	Version: Version,
	Run: func(cmd *cobra.Command, args []string) {
		if os.Geteuid() != 0 {
			log.Println(yellow("Warning: Running without root privileges."))
			log.Println("Run with: sudo ./main")
			log.Printf("")
		}

		if target_ip == "" {
			log.Println(red("Specify Target Ip Address"))
			return
		}

		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

		fmt.Println()
		fmt.Println(green("============ Arp Poisoner " + Version + " ============"))
		fmt.Printf("%-30s %s\n", "Target Ip Address:", target_ip)
		runPoisoner(sigCh)
	},
}

func main() {
	mainCmd.DisableSuggestions = false
	mainCmd.CompletionOptions.DisableDefaultCmd = true
	mainCmd.SetHelpCommand(&cobra.Command{})
	mainCmd.Flags().StringVarP(&target_ip, "targetIp", "t", "", "target IP address")
	if err := mainCmd.Execute(); err != nil {
		panic(err)
	}
}

func runPoisoner(sigCh chan os.Signal) {
	fmt.Println()
	log.Printf(green("Starting Poisoner..."))
	log.Printf(green("Getting Network Tables..."))

	arpTable, err := tables.NewArpTable()
	if err != nil {
		log.Printf(red("Failed to Retrieve ARP Table."))
		log.Printf(red(err))
		return
	}

	routingTable, err := tables.NewRoutingTable()
	if err != nil {
		log.Printf(red("Failed to Retrieve Routing Table."))
		log.Printf(red(err))
		return
	}

	for _, r := range routingTable.Table {
		fmt.Printf("%s dest=%s mask=%s gw=%s metric=%d\n", r.Iface, r.Destination, r.Mask, r.Gateway, r.Metric)
	}

	fmt.Println(arpTable)
}
