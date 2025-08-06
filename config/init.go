package config

import "math/big"

// 默认常量
const (
	// 默认tick
	DefaultTick = 0

	// 默认流动性
	DefaultLiquidity = 0

	// 默认手续费率 (0.3%)
	DefaultFee = 3000

	// 手续费率常量
	FeeHigh   = 100   // 0.01%
	FeeMedium = 500   // 0.05%
	FeeLow    = 10000 // 1%
)

// 工具函数
func newBigIntFromString(s string) *big.Int {
	result, _ := new(big.Int).SetString(s, 10)
	return result
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() Config {
	return Config{
		InitialTick:      DefaultTick,
		InitialLiquidity: big.NewInt(DefaultLiquidity),
		Fee:              DefaultFee,
		Ticks: []TickConfig{
			{Tick: -120, LiquidityNet: big.NewInt(-300000), Initialized: true},
			{Tick: -60, LiquidityNet: big.NewInt(-200000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 60, LiquidityNet: big.NewInt(200000), Initialized: true},
			{Tick: 120, LiquidityNet: big.NewInt(300000), Initialized: true},
			{Tick: 180, LiquidityNet: big.NewInt(400000), Initialized: true},
			{Tick: 240, LiquidityNet: big.NewInt(500000), Initialized: true},
			{Tick: 300, LiquidityNet: big.NewInt(600000), Initialized: true},
		},
	}
}

// GetConcentratedLiquidityConfig 获取集中流动性配置
func GetConcentratedLiquidityConfig() Config {
	return Config{
		InitialTick:      DefaultTick,
		InitialLiquidity: big.NewInt(500000),
		Fee:              DefaultFee,
		Ticks: []TickConfig{
			// 负价格区间（token0更贵）
			{Tick: -300, LiquidityNet: big.NewInt(-800000), Initialized: true},
			{Tick: -240, LiquidityNet: big.NewInt(-600000), Initialized: true},
			{Tick: -180, LiquidityNet: big.NewInt(-400000), Initialized: true},
			{Tick: -120, LiquidityNet: big.NewInt(-200000), Initialized: true},
			{Tick: -60, LiquidityNet: big.NewInt(-100000), Initialized: true},

			// 中心点
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},

			// 正价格区间（token1更贵）
			{Tick: 60, LiquidityNet: big.NewInt(100000), Initialized: true},
			{Tick: 120, LiquidityNet: big.NewInt(200000), Initialized: true},
			{Tick: 180, LiquidityNet: big.NewInt(400000), Initialized: true},
			{Tick: 240, LiquidityNet: big.NewInt(600000), Initialized: true},
			{Tick: 300, LiquidityNet: big.NewInt(800000), Initialized: true},
		},
	}
}

// GetUniformLiquidityConfig 获取均匀分布配置
func GetUniformLiquidityConfig() Config {
	return Config{
		InitialTick:      DefaultTick,
		InitialLiquidity: big.NewInt(DefaultLiquidity),
		Fee:              DefaultFee,
		Ticks: []TickConfig{
			{Tick: -300, LiquidityNet: big.NewInt(-500000), Initialized: true},
			{Tick: -200, LiquidityNet: big.NewInt(-500000), Initialized: true},
			{Tick: -100, LiquidityNet: big.NewInt(-500000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 100, LiquidityNet: big.NewInt(500000), Initialized: true},
			{Tick: 200, LiquidityNet: big.NewInt(500000), Initialized: true},
			{Tick: 300, LiquidityNet: big.NewInt(500000), Initialized: true},
		},
	}
}

// GetSingleSidedLiquidityConfig 获取单边流动性配置
func GetSingleSidedLiquidityConfig() Config {
	return Config{
		InitialTick:      DefaultTick,
		InitialLiquidity: big.NewInt(2000000),
		Fee:              DefaultFee,
		Ticks: []TickConfig{
			// 只在正价格区间有流动性
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 60, LiquidityNet: big.NewInt(1000000), Initialized: true},
			{Tick: 120, LiquidityNet: big.NewInt(1000000), Initialized: true},
			{Tick: 180, LiquidityNet: big.NewInt(1000000), Initialized: true},
			{Tick: 240, LiquidityNet: big.NewInt(1000000), Initialized: true},
			{Tick: 300, LiquidityNet: big.NewInt(1000000), Initialized: true},
		},
	}
}

// GetHighFeeConfig 获取高手续费率配置 (0.01%)
func GetHighFeeConfig() Config {
	return Config{
		InitialTick:      DefaultTick,
		InitialLiquidity: big.NewInt(2000000),
		Fee:              FeeHigh,
		Ticks: []TickConfig{
			{Tick: -2, LiquidityNet: big.NewInt(-500000), Initialized: true},
			{Tick: -1, LiquidityNet: big.NewInt(-300000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 1, LiquidityNet: big.NewInt(300000), Initialized: true},
			{Tick: 2, LiquidityNet: big.NewInt(500000), Initialized: true},
		},
	}
}

// GetMediumFeeConfig 获取中等手续费率配置 (0.05%)
func GetMediumFeeConfig() Config {
	return Config{
		InitialTick:      DefaultTick,
		InitialLiquidity: big.NewInt(1500000),
		Fee:              FeeMedium,
		Ticks: []TickConfig{
			{Tick: -30, LiquidityNet: big.NewInt(-600000), Initialized: true},
			{Tick: -20, LiquidityNet: big.NewInt(-400000), Initialized: true},
			{Tick: -10, LiquidityNet: big.NewInt(-200000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 10, LiquidityNet: big.NewInt(200000), Initialized: true},
			{Tick: 20, LiquidityNet: big.NewInt(400000), Initialized: true},
			{Tick: 30, LiquidityNet: big.NewInt(600000), Initialized: true},
		},
	}
}

// GetLowFeeConfig 获取低手续费率配置 (1%)
func GetLowFeeConfig() Config {
	return Config{
		InitialTick:      DefaultTick,
		InitialLiquidity: big.NewInt(800000),
		Fee:              FeeLow,
		Ticks: []TickConfig{
			{Tick: -400, LiquidityNet: big.NewInt(-400000), Initialized: true},
			{Tick: -200, LiquidityNet: big.NewInt(-200000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 200, LiquidityNet: big.NewInt(200000), Initialized: true},
			{Tick: 400, LiquidityNet: big.NewInt(400000), Initialized: true},
		},
	}
}
