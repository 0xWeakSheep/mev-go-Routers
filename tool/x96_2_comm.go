package tool

import (
	"math/big"
)

// X96ToPrice 将X96格式的价格转换为正常价格
func X96ToPrice(x96Price *big.Int) *big.Float {
	// X96格式：价格 = x96Price / 2^96
	q96 := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))
	x96Float := new(big.Float).SetInt(x96Price)

	price := new(big.Float).Quo(x96Float, q96)
	return price
}

// PriceToX96 将正常价格转换为X96格式
func PriceToX96(price *big.Float) *big.Int {
	// X96格式：x96Price = price * 2^96
	q96 := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 96))

	x96Float := new(big.Float).Mul(price, q96)
	resultInt := new(big.Int)
	x96Float.Int(resultInt)

	return resultInt
}
