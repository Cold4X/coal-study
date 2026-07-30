package equipment

import "log/slog"

type EquipmentType string

const (
	EquipmentTypePickaxe     EquipmentType = "pickaxe"
	EquipmentTypeVentilation EquipmentType = "ventilation"
	EquipmentTypeTrolleys    EquipmentType = "trolleys"
)

const (
	EquipmentPickaxeCost     int64 = 3000
	EquipmentVentilationCost int64 = 15000
	EquipmentTrolleysCost    int64 = 50000
)

type Equipment struct {
	// Кирки
	pickaxe bool

	// Вентиляция
	ventilation bool

	// Вагонетки
	trolleys bool
}

func NewEquipment() Equipment {
	return Equipment{}
}

func (e *Equipment) BuyPickaxe() {
	e.pickaxe = true

	slog.Info("equipment purchased", "item", "pickaxe")
}

func (e *Equipment) BuyVentilation() {
	e.ventilation = true

	slog.Info("equipment purchased", "item", "ventilation")
}

func (e *Equipment) BuyTrolleys() {
	e.trolleys = true

	slog.Info("equipment purchased", "item", "trolleys")
}

func (e *Equipment) PickaxesPurchased() bool {
	return e.pickaxe
}

func (e *Equipment) VentilationPurchased() bool {
	return e.ventilation
}

func (e *Equipment) TrolleysPurchased() bool {
	return e.trolleys
}

func (e *Equipment) AllBought() bool {
	return e.PickaxesPurchased() && e.VentilationPurchased() && e.TrolleysPurchased()
}
