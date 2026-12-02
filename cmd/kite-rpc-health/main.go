package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/JackCC703/kite-rpc-health/internal/checker"
)

func main() {
	rpcURL := flag.String("rpc", "https://rpc-testnet.gokite.ai/", "KiteAI testnet RPC endpoint")
	timeout := flag.Duration("timeout", 8*time.Second, "per-request timeout")
	minBlock := flag.Uint64("min-block", 0, "minimum acceptable block number (0 disables threshold)")
	peers := flag.String("compare", "", "additional comma-separated RPC endpoints")
	maxLag := flag.Uint64("max-lag", 5, "maximum block lag in comparison mode")
	maxAge := flag.Duration("max-block-age", 0, "maximum latest block age (0 disables check)")
	maxLatency := flag.Duration("max-latency", 0, "maximum total RPC check latency (0 disables check)")
	budget := flag.Duration("check-timeout", 0, "overall check deadline (0 disables deadline)")
	flag.Parse()
	if *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "timeout must be positive")
		os.Exit(2)
	}
	if *maxAge < 0 {
		fmt.Fprintln(os.Stderr, "max-block-age must be nonnegative")
		os.Exit(2)
	}
	if *maxLatency < 0 {
		fmt.Fprintln(os.Stderr, "max-latency must be nonnegative")
		os.Exit(2)
	}
	if *budget < 0 {
		fmt.Fprintln(os.Stderr, "check-timeout must be nonnegative")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *budget > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *budget)
		defer cancel()
	}
	client := checker.NewClient(*timeout)
	var result any
	var healthy bool
	if *peers == "" {
		single := client.CheckWithLimits(ctx, *rpcURL, *minBlock, *maxAge, *maxLatency)
		result, healthy = single, single.Healthy
	} else {
		endpoints := []string{strings.TrimSpace(*rpcURL)}
		seen := map[string]bool{endpoints[0]: true}
		for _, raw := range strings.Split(*peers, ",") {
			endpoint := strings.TrimSpace(raw)
			if endpoint == "" || seen[endpoint] {
				fmt.Fprintln(os.Stderr, "comparison endpoints must be nonempty and distinct")
				os.Exit(2)
			}
			seen[endpoint] = true
			endpoints = append(endpoints, endpoint)
		}
		if endpoints[0] == "" {
			fmt.Fprintln(os.Stderr, "primary RPC endpoint must not be empty")
			os.Exit(2)
		}
		comparison := client.CompareWithLimits(ctx, endpoints, *minBlock, *maxLag, *maxAge, *maxLatency)
		result, healthy = comparison, comparison.Healthy
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !healthy {
		os.Exit(1)
	}
}
