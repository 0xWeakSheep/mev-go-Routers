package main

import (
	"math"
	"math/big"
)

// 交换状态
type SwapState struct {
	AmountSpecifiedRemaining *big.Int // 剩余指定交换数量（用户想要交换但还未完成的代币数量）
	AmountCalculated         *big.Int // 已计算出的交换数量（实际已经交换的代币数量）
	SqrtPriceX96             *big.Int // 当前价格的平方根，使用X96格式表示（价格精度为2^96）
	Tick                     int      // 当前价格对应的tick索引（价格区间的离散化表示）
	FeeGrowth0               *big.Int // 代币0的累计手续费增长率（用于计算流动性提供者的手续费）
	FeeGrowth1               *big.Int // 代币1的累计手续费增长率（用于计算流动性提供者的手续费）
	Liquidity                *big.Int // 当前价格区间的流动性数量（可用于交换的代币总量）
}

// 交换步骤
type SwapStep struct {
	SqrtPriceStartX96 *big.Int
	TickNext          int
	Initialized       bool
	SqrtPriceNextX96  *big.Int
	AmountIn          *big.Int
	AmountOut         *big.Int
	FeeAmount         *big.Int
}

// 执行交换
func (p *Pool) Swap(recipient string, zeroForOne bool, amountSpecified *big.Int, sqrtPriceLimitX96 *big.Int, data []byte) (*big.Int, *big.Int) {
	// 获取当前池状态
	poolState := p.State

	// 初始化交换状态
	state := SwapState{
		AmountSpecifiedRemaining: new(big.Int).Set(amountSpecified),
		AmountCalculated:         big.NewInt(0),
		SqrtPriceX96:             new(big.Int).Set(poolState.SqrtPriceX96),
		Tick:                     poolState.Tick,
		FeeGrowth0:               new(big.Int).Set(poolState.FeeGrowth0),
		FeeGrowth1:               new(big.Int).Set(poolState.FeeGrowth1),
		Liquidity:                new(big.Int).Set(poolState.Liquidity),
	}

	exactInput := amountSpecified.Cmp(big.NewInt(0)) > 0

	// 主交换循环
	for state.AmountSpecifiedRemaining.Cmp(big.NewInt(0)) != 0 && state.SqrtPriceX96.Cmp(sqrtPriceLimitX96) != 0 {
		step := p.computeSwapStep(&state, zeroForOne, sqrtPriceLimitX96)

		// 更新状态
		if exactInput {
			totalAmount := new(big.Int).Add(step.AmountIn, step.FeeAmount)
			state.AmountSpecifiedRemaining.Sub(state.AmountSpecifiedRemaining, totalAmount)
			state.AmountCalculated.Sub(state.AmountCalculated, step.AmountOut)
		} else {
			state.AmountSpecifiedRemaining.Add(state.AmountSpecifiedRemaining, step.AmountOut)
			totalAmount := new(big.Int).Add(step.AmountIn, step.FeeAmount)
			state.AmountCalculated.Add(state.AmountCalculated, totalAmount)
		}

		// 更新费用增长
		if state.Liquidity.Cmp(big.NewInt(0)) > 0 {
			feeGrowthDelta := calculateFeeGrowthDelta(step.FeeAmount, state.Liquidity)
			if zeroForOne {
				state.FeeGrowth0.Add(state.FeeGrowth0, feeGrowthDelta)
			} else {
				state.FeeGrowth1.Add(state.FeeGrowth1, feeGrowthDelta)
			}
		}

		// 处理tick跨越
		if state.SqrtPriceX96.Cmp(step.SqrtPriceNextX96) == 0 {
			if step.Initialized {
				// 跨tick处理
				liquidityNet := p.CrossTick(step.TickNext)
				if zeroForOne {
					liquidityNet = new(big.Int).Neg(liquidityNet)
				}
				state.Liquidity = addDelta(state.Liquidity, liquidityNet)
			}
			if zeroForOne {
				state.Tick = step.TickNext - 1
			} else {
				state.Tick = step.TickNext
			}
		} else if state.SqrtPriceX96.Cmp(step.SqrtPriceStartX96) != 0 {
			state.Tick = p.getTickAtSqrtRatio(state.SqrtPriceX96)
		}
	}

	// 更新池状态
	newPoolState := PoolState{
		SqrtPriceX96: state.SqrtPriceX96,
		Tick:         state.Tick,
		Liquidity:    state.Liquidity,
		FeeGrowth0:   state.FeeGrowth0,
		FeeGrowth1:   state.FeeGrowth1,
		Fee:          poolState.Fee,
	}
	p.State = newPoolState

	// 计算最终数量
	var amount0, amount1 *big.Int
	if zeroForOne == exactInput {
		amount0 = new(big.Int).Sub(amountSpecified, state.AmountSpecifiedRemaining)
		amount1 = state.AmountCalculated
	} else {
		amount0 = state.AmountCalculated
		amount1 = new(big.Int).Sub(amountSpecified, state.AmountSpecifiedRemaining)
	}

	return amount0, amount1
}

// 执行交换直到指定tick
func (p *Pool) SwapUntilTick(recipient string, zeroForOne bool, amountSpecified *big.Int, sqrtPriceLimitX96 *big.Int, targetTick int, data []byte) (*big.Int, *big.Int) {
	// 获取当前池状态
	poolState := p.State

	// 初始化交换状态
	state := SwapState{
		AmountSpecifiedRemaining: new(big.Int).Set(amountSpecified),
		AmountCalculated:         big.NewInt(0),
		SqrtPriceX96:             new(big.Int).Set(poolState.SqrtPriceX96),
		Tick:                     poolState.Tick,
		FeeGrowth0:               new(big.Int).Set(poolState.FeeGrowth0),
		FeeGrowth1:               new(big.Int).Set(poolState.FeeGrowth1),
		Liquidity:                new(big.Int).Set(poolState.Liquidity),
	}

	exactInput := amountSpecified.Cmp(big.NewInt(0)) > 0

	// 主交换循环
	for state.AmountSpecifiedRemaining.Cmp(big.NewInt(0)) != 0 && state.SqrtPriceX96.Cmp(sqrtPriceLimitX96) != 0 {
		step := p.computeSwapStep(&state, zeroForOne, sqrtPriceLimitX96)

		// 更新状态
		if exactInput {
			totalAmount := new(big.Int).Add(step.AmountIn, step.FeeAmount)
			state.AmountSpecifiedRemaining.Sub(state.AmountSpecifiedRemaining, totalAmount)
			state.AmountCalculated.Sub(state.AmountCalculated, step.AmountOut)
		} else {
			state.AmountSpecifiedRemaining.Add(state.AmountSpecifiedRemaining, step.AmountOut)
			totalAmount := new(big.Int).Add(step.AmountIn, step.FeeAmount)
			state.AmountCalculated.Add(state.AmountCalculated, totalAmount)
		}

		// 更新费用增长
		if state.Liquidity.Cmp(big.NewInt(0)) > 0 {
			feeGrowthDelta := calculateFeeGrowthDelta(step.FeeAmount, state.Liquidity)
			if zeroForOne {
				state.FeeGrowth0.Add(state.FeeGrowth0, feeGrowthDelta)
			} else {
				state.FeeGrowth1.Add(state.FeeGrowth1, feeGrowthDelta)
			}
		}

		// 处理tick跨越
		if state.SqrtPriceX96.Cmp(step.SqrtPriceNextX96) == 0 {
			if step.Initialized {
				// 跨tick处理
				liquidityNet := p.CrossTick(step.TickNext)
				if zeroForOne {
					liquidityNet = new(big.Int).Neg(liquidityNet)
				}
				state.Liquidity = addDelta(state.Liquidity, liquidityNet)
			}
			if zeroForOne {
				state.Tick = step.TickNext - 1
			} else {
				state.Tick = step.TickNext
			}
		} else if state.SqrtPriceX96.Cmp(step.SqrtPriceStartX96) != 0 {
			state.Tick = p.getTickAtSqrtRatio(state.SqrtPriceX96)
		}

		// 检查是否达到目标tick
		if zeroForOne {
			// 如果是zeroForOne，检查是否已经达到或超过目标tick
			if state.Tick <= targetTick {
				break
			}
		} else {
			// 如果是!zeroForOne，检查是否已经达到或超过目标tick
			if state.Tick >= targetTick {
				break
			}
		}
	}

	// 计算最终数量
	var amount0, amount1 *big.Int
	if zeroForOne == exactInput {
		amount0 = new(big.Int).Sub(amountSpecified, state.AmountSpecifiedRemaining)
		amount1 = state.AmountCalculated
	} else {
		amount0 = state.AmountCalculated
		amount1 = new(big.Int).Sub(amountSpecified, state.AmountSpecifiedRemaining)
	}

	return amount0, amount1
}

// 计算交换步骤
func (p *Pool) computeSwapStep(state *SwapState, zeroForOne bool, sqrtPriceLimitX96 *big.Int) *SwapStep {
	step := &SwapStep{
		SqrtPriceStartX96: new(big.Int).Set(state.SqrtPriceX96),
	}

	// 获取下一个tick
	step.TickNext, step.Initialized = p.GetNextInitializedTick(state.Tick, zeroForOne)

	// 获取下一个tick的价格
	step.SqrtPriceNextX96 = p.GetSqrtRatioAtTick(step.TickNext)

	// 确定目标价格
	targetPrice := step.SqrtPriceNextX96
	if zeroForOne {
		if step.SqrtPriceNextX96.Cmp(sqrtPriceLimitX96) < 0 {
			targetPrice = sqrtPriceLimitX96
		}
	} else {
		if step.SqrtPriceNextX96.Cmp(sqrtPriceLimitX96) > 0 {
			targetPrice = sqrtPriceLimitX96
		}
	}

	// 计算交换步骤
	state.SqrtPriceX96, step.AmountIn, step.AmountOut, step.FeeAmount = p.ComputeSwapStep(
		state.SqrtPriceX96,
		targetPrice,
		state.Liquidity,
		state.AmountSpecifiedRemaining,
	)

	return step
}

// 计算费用增长增量
func calculateFeeGrowthDelta(feeAmount, liquidity *big.Int) *big.Int {
	q128 := new(big.Int).Lsh(big.NewInt(1), 128)
	return new(big.Int).Div(new(big.Int).Mul(feeAmount, q128), liquidity)
}

// 获取价格对应的tick
func (p *Pool) getTickAtSqrtRatio(sqrtPriceX96 *big.Int) int {
	// 计算基准价格 (tick=0 时的价格)
	basePrice := new(big.Int).Lsh(big.NewInt(1), 96)

	if sqrtPriceX96.Cmp(basePrice) == 0 {
		return 0
	}

	// 计算价格比率
	priceFloat := new(big.Float).SetInt(sqrtPriceX96)
	baseFloat := new(big.Float).SetInt(basePrice)

	ratio := new(big.Float).Quo(priceFloat, baseFloat)
	ratioSquared := new(big.Float).Mul(ratio, ratio)

	ratioFloat, _ := ratioSquared.Float64()
	logRatio := math.Log(ratioFloat)
	tick := int(logRatio / math.Log(1.0001))

	return tick
}
