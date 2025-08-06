package config

import "math/big"

// Config 表示池的配置
type Config struct {
	InitialTick      int
	InitialLiquidity *big.Int
	Fee              uint32
	Ticks            []TickConfig
}

// TickConfig 表示tick配置
type TickConfig struct {
	Tick         int
	LiquidityNet *big.Int
	Initialized  bool
}
