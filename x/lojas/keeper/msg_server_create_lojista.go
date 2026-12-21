package keeper

import (
	"context"

	"github.com/buynnex-corp/byx/x/lojas/types"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateLojista(ctx context.Context, msg *types.MsgCreateLojista) (*types.MsgCreateLojistaResponse, error) {
	return nil, errorsmod.Wrap(sdkerrors.ErrNotSupported, "CreateLojista is deprecated; use CreateMerchant")
}
