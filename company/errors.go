package company

import "errors"

var ErrUnknownMinerType = errors.New("unknown miner type")
var ErrUnknownEquipmentType = errors.New("unknown equipment type")
var ErrInsufficientFunds = errors.New("insufficient funds")
var ErrNotAllEquipmentPurchased = errors.New("not all equipment purchased")
