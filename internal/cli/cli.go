package cli

import (
	"fast-stock-checker/internal/client"
	"log"
	"os"

	"github.com/spf13/cobra"
)

const (
	price = "price"
	info  = "info"
)

var cmd = &cobra.Command{
	Use:   "fsc",
	Short: "Fast Stock Checker",
	Long:  "Fast Stock Checker is a CLI tool checking current exchange stocks price in very quick and easy way.",
	Args:  cobra.ExactArgs(1),
	Run:   runPrice,
}

func Execute() error {
	return cmd.Execute()
}

func init() {
	cmd.Flags().BoolP(price, "p", false, "Latest price of given stock")
	cmd.Flags().BoolP(info, "i", false, "Set of informations about given stock")
}

func runPrice(cmd *cobra.Command, args []string) {
	stockName := args[0]

	getPrice, _ := cmd.Flags().GetBool(price)
	getInfo, _ := cmd.Flags().GetBool(info)

	if !getPrice && !getInfo {
		getPrice = true
	}

	apiKey := os.Getenv("FINNHUB_API_KEY")
	if apiKey == "" {
		log.Fatal("FINNHUB_API_KEY environment variable is not set")
	}
	api := client.NewClient(apiKey)
	api.MakeRequest(stockName, getPrice, getInfo)
}
