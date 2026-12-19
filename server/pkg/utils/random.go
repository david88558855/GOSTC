package utils

import (
	"bytes"
	crand "crypto/rand"
	"math/big"
)

const (
	LatterDict = "abcdefghijklmnopqrstuvwxyz"
	NumDict    = "0123456789"
	AllDict    = LatterDict + NumDict
)

// RandStr 使用密码学安全随机源生成随机字符串
func RandStr(num int, dict string) (str string) {
	if num <= 0 {
		num = 1
	}
	n := len(dict)
	if n == 0 {
		return ""
	}
	max := big.NewInt(int64(n))
	var buf bytes.Buffer
	buf.Grow(num)
	for i := 0; i < num; i++ {
		idx, err := crand.Int(crand.Reader, max)
		if err != nil {
			// 系统随机源不可用属于致命错误，绝不能退回可预测的伪随机序列
			panic("crypto/rand failed: " + err.Error())
		}
		buf.WriteByte(dict[idx.Int64()])
	}
	return buf.String()
}

// RandNum 返回 [0, n) 范围内的密码学安全随机整数
func RandNum(n int) int {
	if n <= 0 {
		return 0
	}
	v, err := crand.Int(crand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return int(v.Int64())
}

// RandStrPrefix 随机字符串固定前缀
func RandStrPrefix(num int, prefix string, dict string) (str string) {
	return prefix + RandStr(num, dict)
}
