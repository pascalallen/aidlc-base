package domain

import (
	"fmt"

	"example.com/shop/internal/domain/money"
)

func Total() string { return fmt.Sprint(money.Zero) }
