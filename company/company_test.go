package company

import (
	"coal_company/company/equipment"
	"coal_company/company/miners"
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func newTestCompany(t *testing.T) *Company {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	return NewCompany(ctx)
}

func TestHireMiner_InsufficientFunds(t *testing.T) {
	c := newTestCompany(t)

	miner, err := c.HireMiner(miners.TypeMinerBasic)

	assert.Nil(t, miner)
	assert.True(t, errors.Is(err, ErrInsufficientFunds))
}

func TestBuyEquipment_DebitsBalance(t *testing.T) {
	c := newTestCompany(t)
	c.statistics.balance.Add(20000)

	_, err := c.BuyEquipment(equipment.EquipmentTypePickaxe)

	assert.NoError(t, err)
	assert.Equal(t, int64(20000-equipment.EquipmentPickaxeCost), c.GetStatistics().Ballance())
}

func TestComplete_MissingEquipment(t *testing.T) {
	c := newTestCompany(t)

	_, err := c.Complete()

	assert.True(t, errors.Is(err, ErrNotAllEquipmentPurchased))
}

func TestConcurrentAccess_NoRace(t *testing.T) {
	c := newTestCompany(t)
	c.statistics.balance.Add(1_000_000)

	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(4)

		go func() {
			defer wg.Done()
			_, _ = c.HireMiner(miners.TypeMinerLittle)
		}()

		go func() {
			defer wg.Done()
			_, _ = c.BuyEquipment(equipment.EquipmentTypePickaxe)
		}()

		go func() {
			defer wg.Done()
			c.GetAllMiners()
		}()

		go func() {
			defer wg.Done()
			c.GetStatistics()
		}()
	}

	wg.Wait()
}
