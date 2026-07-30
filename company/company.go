package company

import (
	"coal_company/company/equipment"
	"coal_company/company/miners"
	"context"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Company struct {
	incomeCh chan miners.Coal

	mtx    sync.RWMutex
	miners map[miners.MinerType]map[uuid.UUID]miners.Miner

	equipment equipment.Equipment

	companyCtx  context.Context
	companyStop context.CancelFunc

	// -----
	statistics *CompanyStatistics
}

func NewCompany(ctx context.Context) *Company {
	companyCtx, companyStop := context.WithCancel(ctx)

	c := &Company{
		incomeCh:    make(chan miners.Coal),
		miners:      make(map[miners.MinerType]map[uuid.UUID]miners.Miner),
		equipment:   equipment.NewEquipment(),
		companyCtx:  companyCtx,
		companyStop: companyStop,

		// -----
		statistics: NewCompanyStatistics(),
	}

	go c.baseIncome()
	go c.collectIncome()

	return c
}

func (c *Company) HireMiner(minerType miners.MinerType) (miners.Miner, error) {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	var miner miners.Miner

	switch minerType {
	case miners.TypeMinerBasic:
		if !c.chargeIfAffordable(miners.BasicMinerSalary) {
			return nil, ErrInsufficientFunds
		}
		miner = miners.NewBasicMiner()

	case miners.TypeMinerLittle:
		if !c.chargeIfAffordable(miners.LittleMinerSalary) {
			return nil, ErrInsufficientFunds
		}
		miner = miners.NewLittleMiner()

	case miners.TypeMinerPowerful:
		if !c.chargeIfAffordable(miners.PowerfulMinerSalary) {
			return nil, ErrInsufficientFunds
		}
		miner = miners.NewPowerfulMiner()

	default:
		return nil, ErrUnknownMinerType
	}

	info := miner.Info()

	if c.miners[info.MinerType] == nil {
		c.miners[info.MinerType] = make(map[uuid.UUID]miners.Miner)
	}

	c.miners[info.MinerType][info.ID] = miner

	coalCh := miner.Run(c.companyCtx)

	go func() {
		for v := range coalCh {
			c.incomeCh <- v
		}

		c.mtx.Lock()
		delete(c.miners[info.MinerType], info.ID)

		if len(c.miners[minerType]) == 0 {
			delete(c.miners, info.MinerType)
		}
		c.mtx.Unlock()
	}()

	c.statistics.totalMinersStatistics[minerType]++

	return miner, nil
}

func (c *Company) GetAllMiners() map[miners.MinerType]map[uuid.UUID]miners.Miner {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	tmp := make(map[miners.MinerType]map[uuid.UUID]miners.Miner)
	for minerType, minersMap := range c.miners {
		tmp[minerType] = make(map[uuid.UUID]miners.Miner)

		for k, v := range minersMap {
			tmp[minerType][k] = v
		}
	}

	return tmp
}

func (c *Company) GetMinersByType(minerType miners.MinerType) map[uuid.UUID]miners.Miner {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	tmp := make(map[uuid.UUID]miners.Miner)
	for k, v := range c.miners[minerType] {
		tmp[k] = v
	}

	return tmp
}

func (c *Company) BuyEquipment(equipmentType equipment.EquipmentType) (equipment.Equipment, error) {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	switch equipmentType {
	case equipment.EquipmentTypePickaxe:
		if !c.chargeIfAffordable(equipment.EquipmentPickaxeCost) {
			return equipment.Equipment{}, ErrInsufficientFunds
		}
		c.equipment.BuyPickaxe()
	case equipment.EquipmentTypeVentilation:
		if !c.chargeIfAffordable(equipment.EquipmentVentilationCost) {
			return equipment.Equipment{}, ErrInsufficientFunds
		}
		c.equipment.BuyVentilation()
	case equipment.EquipmentTypeTrolleys:
		if !c.chargeIfAffordable(equipment.EquipmentTrolleysCost) {
			return equipment.Equipment{}, ErrInsufficientFunds
		}
		c.equipment.BuyTrolleys()
	default:
		return equipment.Equipment{}, ErrUnknownEquipmentType
	}

	return c.equipment, nil
}

// chargeIfAffordable debits cost from the balance if sufficient funds exist.
// Caller must already hold c.mtx.
func (c *Company) chargeIfAffordable(cost int64) bool {
	if c.statistics.balance.Load() < cost {
		return false
	}

	c.statistics.balance.Add(-cost)

	return true
}

func (c *Company) GetEquipment() equipment.Equipment {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	return c.equipment
}

func (c *Company) Complete() (CompanyStatistics, error) {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	if !c.equipment.AllBought() {
		return CompanyStatistics{}, ErrNotAllEquipmentPurchased
	}

	c.companyStop()

	now := time.Now()
	c.statistics.completedTime = &now

	return c.snapshotStatisticsLocked(), nil
}

func (c *Company) GetStatistics() CompanyStatistics {
	c.mtx.RLock()
	defer c.mtx.RUnlock()

	return c.snapshotStatisticsLocked()
}

// snapshotStatisticsLocked returns a copy of the company statistics that shares no
// mutable state with the live struct. Caller must already hold c.mtx (R)Lock.
func (c *Company) snapshotStatisticsLocked() CompanyStatistics {
	s := *c.statistics
	s.totalMinersStatistics = maps.Clone(c.statistics.totalMinersStatistics)

	return s
}

func (c *Company) collectIncome() {
	for {
		select {
		case <-c.companyCtx.Done():
			return
		case income := <-c.incomeCh:
			c.statistics.balance.Add(int64(income))
			slog.Debug("balance updated", "balance", c.statistics.balance.Load())

			c.statistics.totalEarned.Add(int64(income))
		}
	}
}

func (c *Company) baseIncome() {
	for {
		select {
		case <-c.companyCtx.Done():
			return

		case <-time.After(1 * time.Second):
		}

		select {
		case <-c.companyCtx.Done():
			return
		case c.incomeCh <- 1:
		}
	}
}
