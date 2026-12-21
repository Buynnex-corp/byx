package keeper

import (
	"context"
	"strconv"

	"github.com/buynnex-corp/byx/x/lojas/types"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkmath "cosmossdk.io/math"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) TransferirByx(ctx context.Context, msg *types.MsgTransferirByx) (*types.MsgTransferirByxResponse, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	fromID, err := strconv.ParseUint(msg.DeLojistaId, 10, 64)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "de_lojista_id inválido")
	}
	toID, err := strconv.ParseUint(msg.ParaLojistaId, 10, 64)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "para_lojista_id inválido")
	}
	if fromID == toID {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "origem e destino não podem ser iguais")
	}

	val, ok := sdkmath.NewIntFromString(msg.Valor)
	if !ok || !val.IsPositive() {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "valor inválido")
	}

	from, err := k.GetMerchant(ctx, fromID)
	if err != nil {
		if errorsmod.IsOf(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrapf(sdkerrors.ErrKeyNotFound, "lojista %d não encontrado", fromID)
		}
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "falha ao carregar lojista de origem")
	}

	// Move moedas de verdade da conta do dono, então só a assinatura do dono serve.
	// Operador e administrador do faucet não gastam a conta de outra pessoa.
	if msg.Creator != from.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "só o dono da loja de origem pode transferir")
	}

	to, err := k.GetMerchant(ctx, toID)
	if err != nil {
		if errorsmod.IsOf(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrapf(sdkerrors.ErrKeyNotFound, "lojista %d não encontrado", toID)
		}
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "falha ao carregar lojista destino")
	}

	fromAddr, err := k.addressCodec.StringToBytes(from.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "dono da loja de origem inválido")
	}
	toAddr, err := k.addressCodec.StringToBytes(to.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "dono da loja de destino inválido")
	}
	if err := k.bankKeeper.SendCoins(ctx, fromAddr, toAddr, sdk.NewCoins(sdk.NewCoin(types.DenomBYX, val))); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("lojas_transferir",
			sdk.NewAttribute("de", msg.DeLojistaId),
			sdk.NewAttribute("para", msg.ParaLojistaId),
			sdk.NewAttribute("valor", msg.Valor),
			sdk.NewAttribute("admin", msg.Creator),
		),
	)
	return &types.MsgTransferirByxResponse{}, nil
}
