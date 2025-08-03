package main

import (
	"math"
	"math/big"
)

// 简化的池状态
type PoolState struct {
	SqrtPriceX96 *big.Int
	Tick         int
	Liquidity    *big.Int
	FeeGrowth0   *big.Int
	FeeGrowth1   *big.Int
	Fee          uint32 // 添加手续费率
}

// 简化的tick状态
type TickState struct {
	LiquidityNet *big.Int
	Initialized  bool
}

// 全局状态
var (
	poolState PoolState
	tickMap   map[int]*TickState
)

// 初始化
func init() {
	// 初始化池状态
	poolState = PoolState{
		SqrtPriceX96: newBigIntFromString("79228162514264337593543950336"), // 2^96
		Tick:         0,
		Liquidity:    big.NewInt(1000000),
		FeeGrowth0:   big.NewInt(0),
		FeeGrowth1:   big.NewInt(0),
		Fee:          3000, // 0.3%
	}

	// 初始化tick映射
	tickMap = make(map[int]*TickState)

	// 设置示例tick
	setupTicks()
}

// 设置tick
func setupTicks() {
	// 根据手续费率获取tickSpacing
	tickSpacing := GetTickSpacing(poolState.Fee)

	// 示例tick设置 - 使用正确的tickSpacing
	tickPositions := []int{
		-2 * tickSpacing, -1 * tickSpacing, 0,
		tickSpacing, 2 * tickSpacing, 3 * tickSpacing,
		4 * tickSpacing, 5 * tickSpacing,
	}

	for _, tick := range tickPositions {
		tickMap[tick] = &TickState{
			LiquidityNet: big.NewInt(200000),
			Initialized:  true,
		}
	}

	// 设置流动性净额（负tick为负值）
	tickMap[-2*tickSpacing].LiquidityNet = big.NewInt(-300000)
	tickMap[-1*tickSpacing].LiquidityNet = big.NewInt(-200000)
	tickMap[0].LiquidityNet = big.NewInt(0)
	tickMap[tickSpacing].LiquidityNet = big.NewInt(200000)
	tickMap[2*tickSpacing].LiquidityNet = big.NewInt(300000)
	tickMap[3*tickSpacing].LiquidityNet = big.NewInt(400000)
	tickMap[4*tickSpacing].LiquidityNet = big.NewInt(500000)
	tickMap[5*tickSpacing].LiquidityNet = big.NewInt(600000)
}

// 根据手续费率获取tickSpacing
func GetTickSpacing(fee uint32) int {
	switch fee {
	case 100: // 0.01%
		return 1
	case 500: // 0.05%
		return 10
	case 3000: // 0.3%
		return 60
	case 10000: // 1%
		return 200
	default:
		return 60 // 默认值
	}
}

// 获取池状态
func GetPoolState() PoolState {
	return poolState
}

// 设置池状态
func SetPoolState(state PoolState) {
	poolState = state
}

// 获取tick状态
func GetTickState(tick int) *TickState {
	return tickMap[tick]
}

// 设置tick状态
func SetTickState(tick int, state *TickState) {
	tickMap[tick] = state
}

// 获取下一个初始化的tick
func GetNextInitializedTick(currentTick int, zeroForOne bool) (int, bool) {
	tickSpacing := GetTickSpacing(poolState.Fee)

	if zeroForOne {
		// 向下查找
		for tick := currentTick - tickSpacing; tick >= -887272; tick -= tickSpacing {
			if tickState := GetTickState(tick); tickState != nil && tickState.Initialized {
				return tick, true
			}
		}
		return -887272, false
	} else {
		// 向上查找
		for tick := currentTick + tickSpacing; tick <= 887272; tick += tickSpacing {
			if tickState := GetTickState(tick); tickState != nil && tickState.Initialized {
				return tick, true
			}
		}
		return 887272, false
	}
}

// 获取tick对应的价格
func GetSqrtRatioAtTick(tick int) *big.Int {
	basePrice := newBigIntFromString("79228162514264337593543950336")
	if tick == 0 {
		return basePrice
	}

	tickFactor := math.Pow(1.0001, float64(tick)/2.0)
	tickFactorBig := new(big.Float).SetFloat64(tickFactor)

	result := new(big.Float).SetInt(basePrice)
	result.Mul(result, tickFactorBig)

	resultInt := new(big.Int)
	result.Int(resultInt)
	return resultInt
}

// 跨tick处理
func CrossTick(tick int) *big.Int {
	tickState := GetTickState(tick)
	if tickState == nil || !tickState.Initialized {
		return big.NewInt(0)
	}
	return tickState.LiquidityNet
}

// 计算交换步骤
func ComputeSwapStep(
	sqrtPriceCurrent *big.Int,
	sqrtPriceTarget *big.Int,
	liquidity *big.Int,
	amountRemaining *big.Int,
) (*big.Int, *big.Int, *big.Int, *big.Int) {
	// 计算价格差异
	priceDiff := new(big.Int).Sub(sqrtPriceTarget, sqrtPriceCurrent)

	// 计算输入数量
	amountIn := new(big.Int).Mul(priceDiff, liquidity)
	amountIn.Div(amountIn, sqrtPriceCurrent)

	// 计算手续费
	feeAmount := new(big.Int).Div(amountIn, big.NewInt(int64(1000000/poolState.Fee)))

	// 计算输出数量
	amountOut := new(big.Int).Sub(amountIn, feeAmount)

	// 新价格
	newPrice := new(big.Int).Add(sqrtPriceCurrent, priceDiff)

	return newPrice, amountIn, amountOut, feeAmount
}

// 工具函数
func newBigIntFromString(s string) *big.Int {
	result, _ := new(big.Int).SetString(s, 10)
	return result
}

func addDelta(a, b *big.Int) *big.Int {
	return new(big.Int).Add(a, b)
}
