package converters

import (
	"fmt"
	"math/big"
)

func stringToBigInt(s string) (*big.Int, error) {
	bi := new(big.Int)
	if _, ok := bi.SetString(s, 10); !ok {
		return nil, fmt.Errorf("invalid big int string: %s", s)
	}
	return bi, nil
}
