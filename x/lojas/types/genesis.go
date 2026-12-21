package types

import (
	"encoding/hex"
	"fmt"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:       DefaultParams(),
		MerchantList: []Merchant{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	merchantIdMap := make(map[uint64]bool)
	merchantCount := gs.GetMerchantCount()
	for _, elem := range gs.MerchantList {
		if _, ok := merchantIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for merchant")
		}
		if elem.Id >= merchantCount {
			return fmt.Errorf("merchant id should be lower or equal than the last id")
		}
		merchantIdMap[elem.Id] = true
	}

	sales := make(map[uint64]bool)
	for _, sale := range gs.Sales {
		if sale.Id == 0 || sale.Id > gs.SalesCount || sales[sale.Id] {
			return fmt.Errorf("sale id %d invalid or duplicated", sale.Id)
		}
		sales[sale.Id] = true
	}
	type day struct{ loja, day uint64 }
	days := make(map[day]bool)
	for _, c := range gs.DailyCashback {
		if days[day{c.LojaId, c.Day}] {
			return fmt.Errorf("duplicate daily cashback for loja %d day %d", c.LojaId, c.Day)
		}
		days[day{c.LojaId, c.Day}] = true
	}
	deleted := make(map[uint64]bool)
	for _, d := range gs.DeletedMerchants {
		if d.Id == 0 || d.Id >= merchantCount || deleted[d.Id] || merchantIdMap[d.Id] {
			return fmt.Errorf("deleted merchant id %d invalid or duplicated", d.Id)
		}
		if _, err := sdk.AccAddressFromBech32(d.Owner); err != nil {
			return fmt.Errorf("deleted merchant %d owner: %w", d.Id, err)
		}
		deleted[d.Id] = true
	}

	if gs.Params == (Params{}) {
		gs.Params = DefaultParams()
	}
	requests := make(map[[2]string]bool)
	for _, record := range gs.MerchantRequests {
		key := [2]string{record.Creator, record.RequestId}
		if requests[key] {
			return fmt.Errorf("duplicate merchant request")
		}
		requests[key] = true
		if _, err := sdk.AccAddressFromBech32(record.Creator); err != nil {
			return fmt.Errorf("invalid merchant request creator: %w", err)
		}
		if !ValidMerchantRequestID(record.RequestId) {
			return fmt.Errorf("invalid merchant request id")
		}
		hash, err := hex.DecodeString(record.PayloadSha256)
		if err != nil || len(hash) != 32 {
			return fmt.Errorf("invalid merchant request payload hash")
		}
		if record.MerchantId == 0 || record.MerchantId >= merchantCount {
			return fmt.Errorf("merchant request references an unallocated merchant id")
		}
		for _, merchant := range gs.MerchantList {
			if merchant.Id == record.MerchantId && merchant.Creator != record.Creator {
				return fmt.Errorf("merchant request creator mismatch")
			}
		}
	}

	return gs.Params.Validate()
}
