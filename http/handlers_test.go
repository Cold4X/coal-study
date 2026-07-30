package http

import (
	"coal_company/company/miners"
	output_dto "coal_company/http/dto/output"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandleGetMinersSalaries(t *testing.T) {
	handlers := NewHTTPHandlers(nil)

	req := httptest.NewRequest(http.MethodGet, "/miners/salaries", nil)
	rec := httptest.NewRecorder()

	handlers.HandleGetMinersSalaries(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var salaries output_dto.MinersSalariesDTO
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &salaries))

	assert.Equal(t, int64(miners.LittleMinerSalary), salaries.LittleMinerSalary)
	assert.Equal(t, int64(miners.BasicMinerSalary), salaries.BasicMinerSalary)
	assert.Equal(t, int64(miners.PowerfulMinerSalary), salaries.PowerfulMinerSalary)
}
