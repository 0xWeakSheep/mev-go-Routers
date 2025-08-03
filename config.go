package main

import (
	"math/big"
)

// 配置结构
type Config struct {
	InitialTick      int
	InitialPrice     *big.Int
	InitialLiquidity *big.Int
	Fee              uint32 // 添加手续费率
	Ticks            []TickConfig
}

// Tick配置
type TickConfig struct {
	Tick         int
	LiquidityNet *big.Int
	Initialized  bool
}

// 默认配置
func GetDefaultConfig() Config {
	return Config{
		InitialTick:      0,
		InitialPrice:     newBigIntFromString("79228162514264337593543950336"), // 2^96
		InitialLiquidity: big.NewInt(1000000),
		Fee:              3000, // 0.3%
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

// 应用配置
func ApplyConfig(config Config) {
	// 设置池状态
	poolState := PoolState{
		SqrtPriceX96: config.InitialPrice,
		Tick:         config.InitialTick,
		Liquidity:    config.InitialLiquidity,
		FeeGrowth0:   big.NewInt(0),
		FeeGrowth1:   big.NewInt(0),
		Fee:          config.Fee,
	}
	SetPoolState(poolState)

	// 清空现有tick
	tickMap = make(map[int]*TickState)

	// 设置tick
	for _, tickConfig := range config.Ticks {
		tickMap[tickConfig.Tick] = &TickState{
			LiquidityNet: tickConfig.LiquidityNet,
			Initialized:  tickConfig.Initialized,
		}
	}
}

// 示例：设置不同的流动性分布
func SetupConcentratedLiquidity() {
	config := Config{
		InitialTick:      0,
		InitialPrice:     newBigIntFromString("79228162514264337593543950336"),
		InitialLiquidity: big.NewInt(500000),
		Fee:              3000, // 0.3%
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
	ApplyConfig(config)
}

// 示例：设置均匀分布的流动性
func SetupUniformLiquidity() {
	config := Config{
		InitialTick:      0,
		InitialPrice:     newBigIntFromString("79228162514264337593543950336"),
		InitialLiquidity: big.NewInt(1000000),
		Fee:              3000, // 0.3%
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
	ApplyConfig(config)
}

// 示例：设置单边流动性
func SetupSingleSidedLiquidity() {
	config := Config{
		InitialTick:      0,
		InitialPrice:     newBigIntFromString("79228162514264337593543950336"),
		InitialLiquidity: big.NewInt(2000000),
		Fee:              3000, // 0.3%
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
	ApplyConfig(config)
}

// 新增：不同手续费率的配置示例

// 0.01% 手续费率配置（高精度）
func SetupHighFeePool() {
	tickSpacing := GetTickSpacing(100)
	config := Config{
		InitialTick:      0,
		InitialPrice:     newBigIntFromString("79228162514264337593543950336"),
		InitialLiquidity: big.NewInt(2000000),
		Fee:              100, // 0.01%
		Ticks: []TickConfig{
			{Tick: -2 * tickSpacing, LiquidityNet: big.NewInt(-500000), Initialized: true},
			{Tick: -1 * tickSpacing, LiquidityNet: big.NewInt(-300000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 1 * tickSpacing, LiquidityNet: big.NewInt(300000), Initialized: true},
			{Tick: 2 * tickSpacing, LiquidityNet: big.NewInt(500000), Initialized: true},
		},
	}
	ApplyConfig(config)
}

// 0.05% 手续费率配置
func SetupMediumFeePool() {
	tickSpacing := GetTickSpacing(500)
	config := Config{
		InitialTick:      0,
		InitialPrice:     newBigIntFromString("79228162514264337593543950336"),
		InitialLiquidity: big.NewInt(1500000),
		Fee:              500, // 0.05%
		Ticks: []TickConfig{
			{Tick: -3 * tickSpacing, LiquidityNet: big.NewInt(-600000), Initialized: true},
			{Tick: -2 * tickSpacing, LiquidityNet: big.NewInt(-400000), Initialized: true},
			{Tick: -1 * tickSpacing, LiquidityNet: big.NewInt(-200000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 1 * tickSpacing, LiquidityNet: big.NewInt(200000), Initialized: true},
			{Tick: 2 * tickSpacing, LiquidityNet: big.NewInt(400000), Initialized: true},
			{Tick: 3 * tickSpacing, LiquidityNet: big.NewInt(600000), Initialized: true},
		},
	}
	ApplyConfig(config)
}

// 1% 手续费率配置（低精度）
func SetupLowFeePool() {
	tickSpacing := GetTickSpacing(10000)
	config := Config{
		InitialTick:      0,
		InitialPrice:     newBigIntFromString("79228162514264337593543950336"),
		InitialLiquidity: big.NewInt(800000),
		Fee:              10000, // 1%
		Ticks: []TickConfig{
			{Tick: -2 * tickSpacing, LiquidityNet: big.NewInt(-400000), Initialized: true},
			{Tick: -1 * tickSpacing, LiquidityNet: big.NewInt(-200000), Initialized: true},
			{Tick: 0, LiquidityNet: big.NewInt(0), Initialized: true},
			{Tick: 1 * tickSpacing, LiquidityNet: big.NewInt(200000), Initialized: true},
			{Tick: 2 * tickSpacing, LiquidityNet: big.NewInt(400000), Initialized: true},
		},
	}
	ApplyConfig(config)
}
