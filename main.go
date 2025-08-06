package main

import (
	"fmt"
	"math/big"
)

func main() {
	fmt.Println("MEV-Go Swap 示例")
	fmt.Println("==================")

	// 创建池实例
	pool := NewPool()

	// 设置一些流动性tick
	pool.Ticks[100] = &TickState{
		LiquidityNet: big.NewInt(1000),
		Initialized:  true,
	}
	pool.Ticks[-200] = &TickState{
		LiquidityNet: big.NewInt(500),
		Initialized:  true,
	}

	// 显示初始状态
	fmt.Printf("初始状态:\n")
	fmt.Printf("当前tick: %d\n", pool.State.Tick)
	fmt.Printf("当前价格: %s\n", getActualPriceRatio(pool.State.SqrtPriceX96))
	fmt.Printf("当前流动性: %s\n", pool.State.Liquidity.String())
	fmt.Printf("当前tick区间流动性: %s\n", pool.State.Liquidity.String())

	// 执行swap：Token1 -> Token0
	fmt.Printf("\n=== 执行swap: Token1 -> Token0 ===\n")
	recipient := "0x1234567890123456789012345678901234567890"
	zeroForOne := false                                // Token1 -> Token0 (价格上升)
	amountSpecified := big.NewInt(10000)               // 指定交换10000个token1
	sqrtPriceLimitX96 := pool.GetSqrtRatioAtTick(150) // 价格限制到tick 200
	data := []byte{}

	fmt.Printf("交换方向: Token1 -> Token0 (价格上升)\n")
	fmt.Printf("指定数量: %s\n", amountSpecified.String())
	fmt.Printf("价格限制: tick 200\n")

	// 执行swap
	amount0, amount1 := pool.Swap(recipient, zeroForOne, amountSpecified, sqrtPriceLimitX96, data)

	fmt.Printf("swap结果:\n")
	fmt.Printf("Amount0 (获得): %s\n", amount0.String())
	fmt.Printf("Amount1 (支付): %s\n", amount1.String())

	// 显示交易后的状态
	fmt.Printf("\n交易后状态:\n")
	fmt.Printf("当前tick: %d\n", pool.State.Tick)
	fmt.Printf("当前价格: %s\n", getActualPriceRatio(pool.State.SqrtPriceX96))
	fmt.Printf("当前流动性: %s\n", pool.State.Liquidity.String())
	fmt.Printf("当前tick区间流动性: %s\n", pool.State.Liquidity.String())
}

// 获取实际价格比率
func getActualPriceRatio(sqrtPriceX96 *big.Int) string {
	q96 := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))
	priceFloat := new(big.Float).SetInt(sqrtPriceX96)
	sqrtPrice := new(big.Float).Quo(priceFloat, q96)
	actualPrice := new(big.Float).Mul(sqrtPrice, sqrtPrice)
	return actualPrice.Text('f', 6)
}
