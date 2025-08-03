package main

import (
	"fmt"
	"math/big"
	"strings"
)

func main() {
	fmt.Println("MEV-Go 简化交换实现 - 头寸配置演示")
	fmt.Println("====================================")

	// 演示不同的流动性配置
	demonstrateConfigurations()
}

func demonstrateConfigurations() {
	// 1. 默认配置
	fmt.Println("1. 默认配置")
	ApplyConfig(GetDefaultConfig())
	showPoolInfo()
	performSwap("默认配置")

	fmt.Println("\n" + strings.Repeat("=", 50) + "\n")

	// 2. 集中流动性配置
	fmt.Println("2. 集中流动性配置")
	SetupConcentratedLiquidity()
	showPoolInfo()
	performSwap("集中流动性配置")

	fmt.Println("\n" + strings.Repeat("=", 50) + "\n")

	// 3. 均匀分布配置
	fmt.Println("3. 均匀分布配置")
	SetupUniformLiquidity()
	showPoolInfo()
	performSwap("均匀分布配置")

	fmt.Println("\n" + strings.Repeat("=", 50) + "\n")

	// 4. 单边流动性配置
	fmt.Println("4. 单边流动性配置")
	SetupSingleSidedLiquidity()
	showPoolInfo()
	performSwap("单边流动性配置")
}

func showPoolInfo() {
	poolState := GetPoolState()
	fmt.Printf("池状态: 价格=%s, Tick=%d, 流动性=%s\n",
		poolState.SqrtPriceX96.String(), poolState.Tick, poolState.Liquidity.String())

	fmt.Println("Tick设置:")
	tickPositions := []int{-300, -240, -180, -120, -60, 0, 60, 120, 180, 240, 300}
	for _, tick := range tickPositions {
		tickState := GetTickState(tick)
		if tickState != nil {
			fmt.Printf("  Tick %d: 流动性净额=%s\n", tick, tickState.LiquidityNet.String())
		}
	}
}

func performSwap(configName string) {
	recipient := "0x1234567890123456789012345678901234567890"
	zeroForOne := true
	amountSpecified := big.NewInt(500000) // 50万wei
	sqrtPriceLimitX96 := newBigIntFromString("70000000000000000000000000000")
	data := []byte("swap_data")

	initialState := GetPoolState()
	amount0, amount1 := Swap(recipient, zeroForOne, amountSpecified, sqrtPriceLimitX96, data)
	finalState := GetPoolState()

	fmt.Printf("交换结果 (%s):\n", configName)
	fmt.Printf("  数量0: %s, 数量1: %s\n", amount0.String(), amount1.String())
	fmt.Printf("  Tick变化: %d -> %d\n", initialState.Tick, finalState.Tick)
	fmt.Printf("  流动性变化: %s -> %s\n", initialState.Liquidity.String(), finalState.Liquidity.String())
}
