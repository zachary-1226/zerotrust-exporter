package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/cloudflare/cloudflare-go"
	"zerotrust-exporter/internal/collector"
	"zerotrust-exporter/internal/config"
)

// Command-line flags
var (
	apiKey        string
	accountID     string
	debug         bool
	enableDevices bool
	enableUsers   bool
	enableTunnels bool
	enableDex     bool
	listenAddr    string
	port          int
	client        *cloudflare.API
)

func init() {
	// Load environment variables if not set by flags
	apiKey = os.Getenv("API_KEY")
	accountID = os.Getenv("ACCOUNT_ID")
	debug = os.Getenv("DEBUG") == "true"
	enableDevices = os.Getenv("DEVICES") == "true"
	enableUsers = os.Getenv("USERS") == "true"
	enableTunnels = os.Getenv("TUNNELS") == "true"
	enableDex = os.Getenv("DEX") == "true"
	listenAddr = os.Getenv("INTERFACE")
	port = 9184 // Default port
	if portEnv := os.Getenv("PORT"); portEnv != "" {
		fmt.Sscanf(portEnv, "%d", &port)
	}

	// Define command-line flags (override env variables if set)
	flag.StringVar(&apiKey, "apikey", apiKey, "Cloudflare API key (required)")
	flag.StringVar(&accountID, "accountid", accountID, "Cloudflare account ID (required)")
	flag.BoolVar(&debug, "debug", debug, "Enable debug mode")
	flag.BoolVar(&enableDevices, "devices", enableDevices, "Enable devices metrics")
	flag.BoolVar(&enableUsers, "users", enableUsers, "Enable users metrics")
	flag.BoolVar(&enableTunnels, "tunnels", enableTunnels, "Enable tunnels metrics")
	flag.BoolVar(&enableDex, "dex", enableDex, "Enable dex metrics")
	flag.StringVar(&listenAddr, "interface", listenAddr, "Listening interface (default: any)")
	flag.IntVar(&port, "port", port, "Listening port (default: 9184)")
	flag.Parse()

	// Ensure required flags are provided
	if apiKey == "" || accountID == "" {
		fmt.Println("未提供 API key 或 Account ID，启用 Mock 测试模式启动服务。")
		apiKey = "mock"
		accountID = "mock"
	}

	// Initialize Cloudflare client
	if apiKey != "mock" {
		var err error
		client, err = cloudflare.NewWithAPIToken(apiKey)
		if err != nil {
			log.Fatalf("Failed to create Cloudflare client: %v", err)
		}
	} else {
		fmt.Println("应用正在以 Mock 模式运行，不会调用 Cloudflare 真实 API。")
	}

	// Initialize config
	config.InitConfig(apiKey, accountID, debug, enableDevices, enableUsers, enableTunnels, enableDex, client)
}

func main() {
	addr := fmt.Sprintf("%s:%d", listenAddr, port)
	if debug {
		// Print debug information on startup
		log.Printf("Zachary 的本地服务已启动，调试模式开启，监听地址: %s", addr)
		log.Printf("Devices metrics enabled: %v", enableDevices)
		log.Printf("Users metrics enabled: %v", enableUsers)
		log.Printf("Tunnels metrics enabled: %v", enableTunnels)
		log.Printf("Dex metrics enabled: %v", enableDex)
		if len(apiKey) >= 4 {
			log.Printf("API Key: %s%s", "************", apiKey[len(apiKey)-4:])
		} else {
			log.Printf("API Key: %s", apiKey)
		}
		log.Printf("Account ID: %s", accountID)
	} else {
		// Print normal startup message
		log.Printf("Zachary 的本地服务已启动，一切正常，监听地址: %s", addr)
	}

	collector.RegisterHandler()
	collector.StartServer(addr)
}
