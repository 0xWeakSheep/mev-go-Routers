package main

import (
	"math"
	"math/big"
	"mev-go/config"
)

// PoolState 表示池的状态
type PoolState struct {
	SqrtPriceX96 *big.Int
	Tick         int
	Liquidity    *big.Int
	FeeGrowth0   *big.Int
	FeeGrowth1   *big.Int
	Fee          uint32
}

// TickState 表示单个tick的状态
type TickState struct {
	LiquidityNet *big.Int
	Initialized  bool
}

// Pool 表示一个Uniswap V3池
type Pool struct {
	State PoolState
	Ticks map[int]*TickState
}

// NewPool 创建新的池实例
func NewPool() *Pool {
	// 根据tick=0计算初始价格
	initialPrice := new(big.Int).Lsh(big.NewInt(1), 96)

	return &Pool{
		State: PoolState{
			SqrtPriceX96: initialPrice,
			Tick:         config.DefaultTick,
			Liquidity:    big.NewInt(config.DefaultLiquidity),
			FeeGrowth0:   big.NewInt(0),
			FeeGrowth1:   big.NewInt(0),
			Fee:          config.DefaultFee,
		},
		Ticks: make(map[int]*TickState),
	}
}

// GetTickSpacing 根据手续费率获取tickSpacing
func (p *Pool) GetTickSpacing() int {
	switch p.State.Fee {
	case config.FeeHigh: // 0.01%
		return 1
	case config.FeeMedium: // 0.05%
		return 10
	case config.DefaultFee: // 0.3%
		return 60
	case config.FeeLow: // 1%
		return 200
	default:
		return 60 // 默认值
	}
}

// GetNextInitializedTick 获取下一个初始化的tick
func (p *Pool) GetNextInitializedTick(currentTick int, zeroForOne bool) (int, bool) {
	tickSpacing := p.GetTickSpacing()

	if zeroForOne {
		// 向下查找
		for tick := currentTick - tickSpacing; tick >= -887272; tick -= tickSpacing {
			if tickState := p.Ticks[tick]; tickState != nil && tickState.Initialized {
				return tick, true
			}
		}
		return -887272, false
	} else {
		// 向上查找
		for tick := currentTick + tickSpacing; tick <= 887272; tick += tickSpacing {
			if tickState := p.Ticks[tick]; tickState != nil && tickState.Initialized {
				return tick, true
			}
		}
		return 887272, false
	}
}

// GetSqrtRatioAtTick 获取tick对应的价格
func (p *Pool) GetSqrtRatioAtTick(tick int) *big.Int {
	// Uniswap V3 的实际逻辑：完全基于tick计算价格
	// 使用 1.0001^(tick/2) 作为价格因子

	if tick == 0 {
		// tick=0 时，价格因子为 1，返回 2^96
		return new(big.Int).Lsh(big.NewInt(1), 96)
	}

	// 计算价格因子：1.0001^(tick/2)
	tickFactor := math.Pow(1.0001, float64(tick)/2.0)

	// 将因子转换为大整数
	// 注意：这里需要将浮点数转换为 X96 格式
	// 方法：将浮点数乘以 2^96，然后转换为整数
	q96 := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))
	tickFactorBig := new(big.Float).Mul(new(big.Float).SetFloat64(tickFactor), q96)

	resultInt := new(big.Int)
	tickFactorBig.Int(resultInt)

	return resultInt
}

// CrossTick 跨tick处理
func (p *Pool) CrossTick(tick int) *big.Int {
	tickState := p.Ticks[tick]
	if tickState == nil || !tickState.Initialized {
		return big.NewInt(0)
	}
	return tickState.LiquidityNet
}

// ComputeSwapStep 计算交换步骤
func (p *Pool) ComputeSwapStep(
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
	feeAmount := new(big.Int).Div(amountIn, big.NewInt(int64(1000000/p.State.Fee)))

	// 计算输出数量
	amountOut := new(big.Int).Sub(amountIn, feeAmount)

	// 新价格
	newPrice := new(big.Int).Add(sqrtPriceCurrent, priceDiff)

	return newPrice, amountIn, amountOut, feeAmount
}

// ApplyConfig 应用配置
func (p *Pool) ApplyConfig(config config.Config) {
	// 根据初始tick计算初始价格
	initialPrice := p.GetSqrtRatioAtTick(config.InitialTick)

	// 设置池状态
	p.State = PoolState{
		SqrtPriceX96: initialPrice,
		Tick:         config.InitialTick,
		Liquidity:    config.InitialLiquidity,
		FeeGrowth0:   big.NewInt(0),
		FeeGrowth1:   big.NewInt(0),
		Fee:          config.Fee,
	}

	// 清空现有tick
	p.Ticks = make(map[int]*TickState)

	// 设置tick
	for _, tickConfig := range config.Ticks {
		p.Ticks[tickConfig.Tick] = &TickState{
			LiquidityNet: tickConfig.LiquidityNet,
			Initialized:  tickConfig.Initialized,
		}
	}
}

func addDelta(a, b *big.Int) *big.Int {
	return new(big.Int).Add(a, b)
}
